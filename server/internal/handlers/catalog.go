package handlers

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/internal/catalog"
	"github.com/lyzer-px/AREA/server/internal/handlers/middleware"
	"github.com/lyzer-px/AREA/server/internal/usecases"
)

// Catalog is what the catalogue routes need from usecases.Catalog.
type Catalog interface {
	List(ctx context.Context, userID uuid.UUID) ([]usecases.ServiceView, error)
	Get(ctx context.Context, userID uuid.UUID, id string) (*usecases.ServiceView, error)
}

type operationSummary struct {
	ID          string `json:"id" example:"send_message" doc:"Fixed: workflows store it"`
	Name        string `json:"name" example:"Send a message"`
	Description string `json:"description" example:"Posts a message in the connected channel"`
}

type serviceSummary struct {
	ID          string `json:"id" example:"discord" doc:"Fixed: workflows store it"`
	Name        string `json:"name" example:"Discord"`
	Description string `json:"description" example:"Messages in a Discord channel"`
	Enabled     bool   `json:"enabled" doc:"False when an admin disabled the service, or when its OAuth client is not set on the server. A disabled service cannot be connected and its workflows do not run"`
	ConnectionFields
	Actions   []operationSummary `json:"actions"`
	Reactions []operationSummary `json:"reactions"`
}

// ConnectionFields is the signed-in user's connection to the service. Exported: Huma leaves unexported embedded
// structs out of the schema.
type ConnectionFields struct {
	Connection  string `json:"connection" enum:"none,active,revoked" doc:"none: not connected. revoked: the service ended AREA's access; reconnect to resume the workflows"`
	AccountName string `json:"account_name,omitempty" example:"jmk" doc:"The account at the service, when connected"`
}

type fieldOutput struct {
	Name     string   `json:"name" example:"text"`
	Type     string   `json:"type" enum:"string,integer,list of strings"`
	Required bool     `json:"required"`
	Options  []string `json:"options,omitempty" doc:"The only values allowed, when the field has a fixed list"`
}

type keyOutput struct {
	Key  string `json:"key" example:"message_id"`
	Type string `json:"type" enum:"string,integer,list of strings"`
}

type actionOutput struct {
	operationSummary
	Detection string        `json:"detection" enum:"webhook,push,polling,clock" doc:"How the server notices the event"`
	Fields    []fieldOutput `json:"fields"`
	Publishes []keyOutput   `json:"publishes"`
}

type reactionOutput struct {
	operationSummary
	Fields    []fieldOutput `json:"fields"`
	Publishes []keyOutput   `json:"publishes"`
}

type serviceDetail struct {
	ID          string `json:"id" example:"discord"`
	Name        string `json:"name" example:"Discord"`
	Description string `json:"description" example:"Messages in a Discord channel"`
	Enabled     bool   `json:"enabled"`
	ConnectionFields
	Actions   []actionOutput   `json:"actions"`
	Reactions []reactionOutput `json:"reactions"`
}

type listServicesOutput struct {
	Body struct {
		Services []serviceSummary `json:"services"`
	}
}

type getServiceInput struct {
	ID string `path:"id" maxLength:"32" example:"timeblock"`
}

type getServiceOutput struct{ Body serviceDetail }

// registerCatalog adds GET /services and GET /services/{id} (UC-S1).
func registerCatalog(api huma.API, deps Deps) {
	huma.Register(api, huma.Operation{
		OperationID: "list-services",
		Method:      http.MethodGet,
		Path:        "/services",
		Summary:     "List the services",
		Description: "The catalogue: each service with its Actions and REActions, and whether it is enabled.",
		Tags:        []string{"Services"},
		Security:    SignedIn,
	}, func(ctx context.Context, _ *struct{}) (*listServicesOutput, error) {
		views, err := deps.Catalog.List(ctx, middleware.User(ctx).ID)
		if err != nil {
			return nil, middleware.ToHTTPError(ctx, err)
		}
		out := &listServicesOutput{}
		out.Body.Services = make([]serviceSummary, 0, len(views))
		for _, v := range views {
			s := serviceSummary{ID: v.ID(), Name: v.Name(), Description: v.Description(), Enabled: v.Enabled,
				ConnectionFields: connection(v), Actions: []operationSummary{}, Reactions: []operationSummary{}}
			for _, a := range v.Actions() {
				s.Actions = append(s.Actions, operationSummary{a.ID, a.Name, a.Description})
			}
			for _, r := range v.Reactions() {
				s.Reactions = append(s.Reactions, operationSummary{r.ID, r.Name, r.Description})
			}
			out.Body.Services = append(out.Body.Services, s)
		}
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "get-service",
		Method:      http.MethodGet,
		Path:        "/services/{id}",
		Summary:     "Get a service",
		Description: "One service, with the fields each Action and REAction takes and the keys it publishes for the nodes after it.",
		Tags:        []string{"Services"},
		Security:    SignedIn,
		Errors:      []int{http.StatusNotFound},
	}, func(ctx context.Context, in *getServiceInput) (*getServiceOutput, error) {
		v, err := deps.Catalog.Get(ctx, middleware.User(ctx).ID, in.ID)
		if err != nil {
			return nil, middleware.ToHTTPError(ctx, err)
		}
		d := serviceDetail{ID: v.ID(), Name: v.Name(), Description: v.Description(), Enabled: v.Enabled,
			ConnectionFields: connection(*v), Actions: []actionOutput{}, Reactions: []reactionOutput{}}
		for _, a := range v.Actions() {
			d.Actions = append(d.Actions, actionOutput{operationSummary{a.ID, a.Name, a.Description}, string(a.Detection), fields(a.Fields), keys(a.Publishes)})
		}
		for _, r := range v.Reactions() {
			d.Reactions = append(d.Reactions, reactionOutput{operationSummary{r.ID, r.Name, r.Description}, fields(r.Fields), keys(r.Publishes)})
		}
		return &getServiceOutput{Body: d}, nil
	})
}

func connection(v usecases.ServiceView) ConnectionFields {
	return ConnectionFields{Connection: v.Connection, AccountName: v.AccountName}
}

func fields(specs []catalog.FieldSpec) []fieldOutput {
	out := make([]fieldOutput, len(specs))
	for i, f := range specs {
		out[i] = fieldOutput{Name: f.Name, Type: string(f.Type), Required: f.Required, Options: f.Options}
	}
	return out
}

func keys(specs []catalog.KeySpec) []keyOutput {
	out := make([]keyOutput, len(specs))
	for i, k := range specs {
		out[i] = keyOutput{Key: k.Key, Type: string(k.Type)}
	}
	return out
}
