package usecases

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/internal/auth"
	"github.com/lyzer-px/AREA/server/internal/catalog"
	"github.com/lyzer-px/AREA/server/internal/models"
	"github.com/lyzer-px/AREA/server/internal/oauth"
	"github.com/lyzer-px/AREA/server/internal/repositories"
)

// The SUBSCRIPTIONS columns a sealed token is bound to (3.7 Service tokens at rest).
const columnAccessToken = "access_token"

// SubscriptionRepository is SUBSCRIPTIONS.
type SubscriptionRepository interface {
	Create(ctx context.Context, s *models.Subscription) error
	ByUserAndService(ctx context.Context, userID uuid.UUID, serviceID string) (*models.Subscription, error)
	ByUser(ctx context.Context, userID uuid.UUID) (map[string]models.Subscription, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

// Connections connects and disconnects services (UC-S2, UC-S3), and opens the stored credential for a call.
type Connections struct {
	registry  *catalog.Registry
	states    ServiceStates
	subs      SubscriptionRepository
	tx        Transactor
	workflows WorkflowRepository
	checker   *Checker
	cipher    *auth.Cipher
	serverURL string // the callbacks are serverURL/services/<id>/callback
	triggers  Arming // set by UseTriggers: triggers reads tokens here, so it is built after
	log       *slog.Logger
	now       func() time.Time // replaced in tests
}

// NewConnections returns the connection use cases.
func NewConnections(registry *catalog.Registry, states ServiceStates, subs SubscriptionRepository, tx Transactor,
	workflows WorkflowRepository, cipher *auth.Cipher, serverURL string, log *slog.Logger) *Connections {
	return &Connections{registry: registry, states: states, subs: subs, tx: tx, workflows: workflows,
		checker: NewChecker(registry, subs), cipher: cipher, serverURL: serverURL, log: log, now: time.Now}
}

// DisconnectResult is UC-S3's output.
type DisconnectResult struct {
	Service           string
	DisabledWorkflows []WorkflowRef // the workflows the disconnection disabled (RG18)
	RevokeFailed      bool          // 4a: the user must remove AREA in the service's settings
}

// WorkflowRef names a workflow in an answer.
type WorkflowRef struct {
	ID   uuid.UUID
	Name string
}

// Start begins connecting the service (UC-S2 steps 1, 2): the service's consent page, and the flow to keep in the
// area_oauth cookie. Refusals: NotFound, NotConfigured service_not_configured, Invalid service_disabled (1b),
// Conflict service_already_connected (1a).
func (c *Connections) Start(ctx context.Context, userID uuid.UUID, serviceID string) (string, oauth.FlowState, error) {
	s, settings, err := c.connectable(ctx, serviceID)
	if err != nil {
		return "", oauth.FlowState{}, err
	}
	_, err = c.subs.ByUserAndService(ctx, userID, serviceID)
	switch {
	case err == nil:
		return "", oauth.FlowState{}, Conflict("service_already_connected")
	case !errors.Is(err, repositories.ErrNotFound):
		return "", oauth.FlowState{}, err
	}
	st := oauth.FlowState{State: oauth.RandomString(32), Verifier: oauth.NewVerifier(), Flow: oauth.FlowConnect,
		Service: serviceID, UserID: userID, Client: "web"}
	return c.flow(s, settings).AuthURL(st.State, st.Verifier, ""), st, nil
}

// Complete ends the flow of st, whose cookie, state and user the caller has checked (3.7 C1 to C4): the code is
// exchanged, the service says who connected, and the credential is stored sealed, as an active subscription
// (UC-S2 steps 5, 6). Nothing is stored on any failure (5b).
func (c *Connections) Complete(ctx context.Context, userID uuid.UUID, st oauth.FlowState, code string) error {
	s, settings, err := c.connectable(ctx, st.Service)
	if err != nil {
		return err
	}
	tok, err := c.flow(s, settings).Exchange(ctx, code, st.Verifier)
	if err != nil {
		return err
	}
	account, err := settings.Account(ctx, tok)
	if err != nil {
		return err
	}
	scopes, _ := tok.Extra("scope").(string)
	if scopes == "" {
		scopes = strings.Join(settings.Scopes, " ")
	}
	now := c.now()
	sub := &models.Subscription{
		ID: uuid.New(), UserID: userID, ServiceID: s.ID(), ExternalAccountID: account.ID, ExternalAccountName: account.Name,
		Status: models.SubscriptionActive, Scopes: scopes, CreatedAt: now, UpdatedAt: now,
	}
	sub.AccessToken = c.cipher.Seal([]byte(account.Credential), sub.ID, columnAccessToken)
	err = c.subs.Create(ctx, sub)
	if errors.Is(err, repositories.ErrDuplicate) {
		// Another flow of the same user connected first: this credential is not kept, so it is ended at the service.
		if settings.Revoke != nil {
			if rerr := settings.Revoke(context.WithoutCancel(ctx), account.Credential); rerr != nil {
				c.log.WarnContext(ctx, "unused credential not revoked", "service", s.ID(), "error", rerr)
			}
		}
		return Conflict("service_already_connected")
	}
	return err
}

// UseTriggers gives Disconnect what disarms the workflows it switches off. cmd calls it once, before serving:
// Connections and Triggers call each other (3.3).
func (c *Connections) UseTriggers(t Arming) { c.triggers = t }

// Disconnect revokes the credential at the service, then, in one transaction, deletes the subscription and
// switches off the user's workflows that use the service, checked again so that they become drafts (UC-S3, RG18).
// A failed revocation still deletes it, and says so (4a).
func (c *Connections) Disconnect(ctx context.Context, userID uuid.UUID, serviceID string) (DisconnectResult, error) {
	s, ok := c.registry.Service(serviceID)
	if !ok {
		return DisconnectResult{}, NotFound()
	}
	sub, err := c.subs.ByUserAndService(ctx, userID, serviceID)
	if errors.Is(err, repositories.ErrNotFound) {
		return DisconnectResult{}, NotFound()
	}
	if err != nil {
		return DisconnectResult{}, err
	}
	result := DisconnectResult{Service: serviceID, DisabledWorkflows: []WorkflowRef{}}
	if settings := s.OAuth(); settings != nil && settings.Revoke != nil {
		credential, err := c.cipher.Open(sub.AccessToken, sub.ID, columnAccessToken)
		if err == nil {
			err = settings.Revoke(ctx, string(credential))
		}
		if err != nil {
			result.RevokeFailed = true
			c.log.WarnContext(ctx, "revocation failed, subscription deleted anyway", "service", serviceID, "user_id", userID, "error", err)
		}
	}
	err = c.tx.InTx(ctx, func(ctx context.Context) error {
		if err := c.subs.Delete(ctx, sub.ID); err != nil {
			return err
		}
		ws, err := c.workflows.UsingService(ctx, userID, serviceID)
		if err != nil {
			return err
		}
		for i := range ws {
			w, err := readWorkflow(&ws[i])
			if err != nil {
				return err
			}
			r, err := c.checker.Check(ctx, userID, &w.Definition)
			if err != nil {
				return err
			}
			if w.Enabled && c.triggers != nil {
				if err := c.triggers.Disarm(ctx, w); err != nil {
					return err
				}
			}
			w.Status, w.Missing, w.Errors, w.Enabled, w.UpdatedAt = r.Status, r.Missing, r.Errors, false, c.now()
			m, err := w.row()
			if err != nil {
				return err
			}
			if err := c.workflows.Update(ctx, m); err != nil {
				return err
			}
			result.DisabledWorkflows = append(result.DisabledWorkflows, WorkflowRef{ID: w.ID, Name: w.Name})
		}
		return nil
	})
	return result, err
}

// Token opens the user's credential at the service, just before a call (RG15). A service with no account gives "".
// Refusals: NotFound when not connected, Invalid service_revoked.
func (c *Connections) Token(ctx context.Context, userID uuid.UUID, serviceID string) (string, error) {
	s, ok := c.registry.Service(serviceID)
	if !ok {
		return "", NotFound()
	}
	if s.OAuth() == nil {
		return "", nil
	}
	sub, err := c.subs.ByUserAndService(ctx, userID, serviceID)
	switch {
	case errors.Is(err, repositories.ErrNotFound):
		return "", NotFound()
	case err != nil:
		return "", err
	case sub.Status != models.SubscriptionActive:
		return "", Invalid("service_revoked")
	}
	credential, err := c.cipher.Open(sub.AccessToken, sub.ID, columnAccessToken)
	if err != nil {
		return "", err
	}
	return string(credential), nil
}

// connectable finds a service a user can connect now.
func (c *Connections) connectable(ctx context.Context, serviceID string) (catalog.Service, *catalog.OAuthSettings, error) {
	s, ok := c.registry.Service(serviceID)
	if !ok {
		return nil, nil, NotFound()
	}
	settings := s.OAuth()
	if settings == nil || !settings.Configured() {
		return nil, nil, NotConfigured("service_not_configured")
	}
	states, err := c.states.States(ctx)
	if err != nil {
		return nil, nil, err
	}
	if !states[serviceID].Enabled {
		return nil, nil, Invalid("service_disabled") // 1b, RG16
	}
	return s, settings, nil
}

func (c *Connections) flow(s catalog.Service, o *catalog.OAuthSettings) *oauth.Flow {
	return oauth.NewFlow(o.ClientID, o.ClientSecret, o.AuthURL, o.TokenURL, c.serverURL+"/services/"+s.ID()+"/callback", o.Scopes)
}
