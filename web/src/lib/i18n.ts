// The interface texts, in English and French (UC-A7, constraint W4). English is the default: any text without
// a French one is shown in English. A key must have both languages, so a missing translation is a type error.

export const languages = ["en", "fr"] as const;
export type Lang = (typeof languages)[number];
export const defaultLang: Lang = "en";

// The choice is kept on the device in this cookie, which the server reads to set the page's language.
export const langCookie = "area_lang";

export function isLang(value: unknown): value is Lang {
  return value === "en" || value === "fr";
}

// pickLang gives the first language of the browser's Accept-Language that the app speaks, English otherwise (UC-A7 1a).
export function pickLang(acceptLanguage: string | null | undefined): Lang {
  for (const part of (acceptLanguage ?? "").split(",")) {
    const tag = part.split(";")[0].trim().slice(0, 2).toLowerCase();
    if (isLang(tag)) return tag;
  }
  return defaultLang;
}

type Bilingual = { en: string; fr: string };

const strings = {
  // Shared by every screen
  "app.name": { en: "AREA", fr: "AREA" },
  "common.skip": { en: "Skip to content", fr: "Aller au contenu" },
  "common.breadcrumb": { en: "Breadcrumb", fr: "Fil d'Ariane" },
  "common.notSignedIn": { en: "Not signed in", fr: "Non connecté" },
  "common.language": { en: "Language", fr: "Langue" },
  "common.theme": { en: "Theme", fr: "Thème" },
  "common.darkTheme": { en: "Dark theme", fr: "Thème sombre" },
  "theme.system": { en: "System", fr: "Système" },
  "theme.light": { en: "Light", fr: "Clair" },
  "theme.dark": { en: "Dark", fr: "Sombre" },

  // The landing page (the front door of a visitor)
  "landing.signIn": { en: "Sign in", fr: "Se connecter" },
  "landing.getStarted": { en: "Get started", fr: "Commencer" },
  "landing.eyebrow": { en: "Workflows that react", fr: "Des workflows qui réagissent" },
  "landing.title": { en: "Your services react the moment something happens.", fr: "Vos services réagissent dès qu'un événement arrive." },
  "landing.lead": {
    en: "Pick a trigger, add the steps that follow, and AREA runs them every time it fires. No code to write.",
    fr: "Choisissez un déclencheur, ajoutez les étapes qui suivent : AREA les exécute à chaque déclenchement. Aucun code à écrire.",
  },
  "landing.flowTitle": { en: "A workflow, as it runs", fr: "Un workflow, pendant son exécution" },
  "landing.flowTrigger": { en: "Time block", fr: "Bloc temporel" },
  "landing.flowTriggerSub": { en: "Every day", fr: "Chaque jour" },
  "landing.flowCondition": { en: "weekday is saturday", fr: "jour de la semaine est samedi" },
  "landing.flowReaction": { en: "Discord", fr: "Discord" },
  "landing.flowReactionSub": { en: "Send message", fr: "Envoyer un message" },
  "landing.featuresTitle": { en: "Built to react fast", fr: "Conçu pour réagir vite" },
  "landing.f1Title": { en: "Reacts as events arrive", fr: "Réagit dès l'arrivée des événements" },
  "landing.f1Text": {
    en: "Services that push events start their workflow the moment the event arrives. Others are checked regularly.",
    fr: "Les services qui envoient leurs événements lancent leur workflow dès leur arrivée. Les autres sont vérifiés régulièrement.",
  },
  "landing.f2Title": { en: "Build it on a canvas", fr: "Construisez-le sur un canevas" },
  "landing.f2Text": {
    en: "Add a trigger, then reactions, then a condition with its then and else branches. Reuse data from earlier steps.",
    fr: "Ajoutez un déclencheur, puis des réactions, puis une condition avec ses branches alors et sinon. Réutilisez les données des étapes précédentes.",
  },
  "landing.f3Title": { en: "Every run is on record", fr: "Chaque exécution est consignée" },
  "landing.f3Text": {
    en: "Follow each run step by step, and see what failed and why.",
    fr: "Suivez chaque exécution étape par étape, et voyez ce qui a échoué et pourquoi.",
  },
  "landing.services": { en: "Available now: the time block and Discord.", fr: "Disponibles maintenant : le bloc temporel et Discord." },
  "landing.ctaTitle": { en: "Launch your first workflow in minutes.", fr: "Lancez votre premier workflow en quelques minutes." },
  "common.loading": { en: "Loading…", fr: "Chargement…" },
  "common.retry": { en: "Try again", fr: "Réessayer" },
  "common.cancel": { en: "Cancel", fr: "Annuler" },
  "common.save": { en: "Save", fr: "Enregistrer" },
  "common.saving": { en: "Saving…", fr: "Enregistrement…" },
  "common.delete": { en: "Delete", fr: "Supprimer" },
  "common.back": { en: "Back", fr: "Retour" },
  "forgot.backToSignIn": { en: "Back to sign in", fr: "Retour à la connexion" },
  "common.next": { en: "Next", fr: "Suivant" },
  "common.previous": { en: "Previous", fr: "Précédent" },
  "common.pageOf": { en: "Page {page} of {total}", fr: "Page {page} sur {total}" },
  "common.dismiss": { en: "Dismiss", fr: "Ignorer" },
  "common.close": { en: "Close", fr: "Fermer" },
  "common.loadFailed": { en: "We could not load this page.", fr: "Impossible de charger cette page." },
  "common.notConnected": {
    en: "This part is not connected to the server yet.",
    fr: "Cette partie n'est pas encore reliée au serveur.",
  },
  "common.signOutFailed": { en: "Could not sign out. Try again.", fr: "Déconnexion impossible. Réessayez." },

  // Main menu
  "nav.main": { en: "Main menu", fr: "Menu principal" },
  "nav.workflows": { en: "Workflows", fr: "Workflows" },
  "nav.templates": { en: "Templates", fr: "Modèles" },
  "nav.services": { en: "Services", fr: "Services" },
  "nav.notices": { en: "Notices", fr: "Notifications" },
  "nav.account": { en: "Account", fr: "Compte" },
  "nav.admin": { en: "Admin", fr: "Administration" },
  "nav.users": { en: "Users", fr: "Utilisateurs" },
  "nav.auditLog": { en: "Audit log", fr: "Journal d'audit" },
  "nav.signOut": { en: "Sign out", fr: "Se déconnecter" },
  "nav.unseen": { en: "{count} not seen", fr: "{count} non vues" },

  // Languages
  "lang.en": { en: "English", fr: "English" },
  "lang.fr": { en: "Français", fr: "Français" },

  // Errors from the API (3.6 Errors): `detail` is never shown
  "err.fallback": { en: "Something went wrong. Try again.", fr: "Une erreur est survenue. Réessayez." },
  "err.wrong_credentials": { en: "Wrong username or password.", fr: "Nom d'utilisateur ou mot de passe incorrect." },
  "err.account_not_confirmed": {
    en: "Your account is not confirmed yet. Open the link we sent you, or ask for a new one.",
    fr: "Votre compte n'est pas encore confirmé. Ouvrez le lien que nous vous avons envoyé, ou demandez-en un nouveau.",
  },
  "err.account_unavailable": { en: "This account is not available.", fr: "Ce compte n'est pas disponible." },
  "err.google_cancelled": { en: "Google sign-in was cancelled.", fr: "La connexion avec Google a été annulée." },
  "err.google_failed": { en: "Google sign-in failed. Try again.", fr: "La connexion avec Google a échoué. Réessayez." },
  "err.google_email_unverified": {
    en: "Your Google email address is not verified. Verify it with Google, then try again.",
    fr: "Votre adresse Google n'est pas vérifiée. Vérifiez-la auprès de Google, puis réessayez.",
  },
  "err.google_unavailable": { en: "Google sign-in is not available on this server.", fr: "La connexion avec Google n'est pas disponible sur ce serveur." },
  "err.username_taken": { en: "This username is taken", fr: "Ce nom d'utilisateur est déjà pris" },
  "err.already_confirmed": { en: "Your account is already confirmed.", fr: "Votre compte est déjà confirmé." },
  "err.link_expired": { en: "This link has expired. Ask for a new one below.", fr: "Ce lien a expiré. Demandez-en un nouveau ci-dessous." },
  "err.link_invalid": { en: "This link is not valid.", fr: "Ce lien n'est pas valide." },
  "err.not_signed_in": { en: "Your session has ended. Sign in again.", fr: "Votre session a pris fin. Reconnectez-vous." },
  "err.not_found": { en: "Not found. It may have been deleted.", fr: "Introuvable. Il a peut-être été supprimé." },
  "err.invalid_input": {
    en: "This workflow cannot be read by the server. Reload the page and try again.",
    fr: "Ce workflow ne peut pas être lu par le serveur. Rechargez la page et réessayez.",
  },
  "err.connect_cancelled": { en: "Connecting was cancelled.", fr: "La connexion a été annulée." },
  "err.connect_failed": { en: "Connecting failed. Try again.", fr: "La connexion a échoué. Réessayez." },
  "err.service_already_connected": { en: "This service is already connected.", fr: "Ce service est déjà connecté." },
  "err.service_disabled": { en: "This service is disabled on this server.", fr: "Ce service est désactivé sur ce serveur." },
  "err.service_not_configured": { en: "This service is not available on this server.", fr: "Ce service n'est pas disponible sur ce serveur." },
  "err.service_revoked": {
    en: "A service of this workflow lost its access. Connect it again in Services.",
    fr: "Un service de ce workflow a perdu son accès. Reconnectez-le dans Services.",
  },
  "err.workflow_not_complete": { en: "This workflow is not complete: fill it in first.", fr: "Ce workflow est incomplet : complétez-le d'abord." },
  "err.run_in_progress": { en: "This workflow is already running. Wait for the run to end.", fr: "Ce workflow est déjà en cours d'exécution. Attendez la fin de l'exécution." },
  "err.too_many_attempts": { en: "Too many attempts. Try again later.", fr: "Trop de tentatives. Réessayez plus tard." },
  "wait.minute": { en: "Too many attempts. Try again in 1 minute.", fr: "Trop de tentatives. Réessayez dans 1 minute." },
  "wait.minutes": { en: "Too many attempts. Try again in {minutes} minutes.", fr: "Trop de tentatives. Réessayez dans {minutes} minutes." },

  // Field reasons (UC-A1 rules)
  "reason.too_short": { en: "Too short.", fr: "Trop court." },
  "reason.too_long": { en: "Too long.", fr: "Trop long." },
  "reason.bad_characters": { en: "Use only letters, digits, _, . and -.", fr: "Utilisez seulement des lettres, des chiffres, _, . et -." },
  "reason.invalid": { en: "Not valid.", fr: "Non valide." },
  "reason.contains_username": { en: "Must not contain your username.", fr: "Ne doit pas contenir votre nom d'utilisateur." },
  "reason.contains_email": { en: "Must not contain your email.", fr: "Ne doit pas contenir votre adresse e-mail." },
  "reason.new_password.too_common": { en: "Too common: choose a less obvious password", fr: "Trop courant : choisissez un mot de passe moins évident" },
  "reason.new_password.too_short": { en: "Too short: at least 12 characters", fr: "Trop court : au moins 12 caractères" },
  "reason.too_common": { en: "Too common. Choose another one.", fr: "Trop courant. Choisissez-en un autre." },

  // Problems of a saved workflow (UC-W3)
  "issue.required": { en: "Required.", fr: "Obligatoire." },
  "issue.too_small": { en: "Too small.", fr: "Trop petit." },
  "issue.too_large": { en: "Too large.", fr: "Trop grand." },
  "issue.too_long": { en: "Too long.", fr: "Trop long." },
  "issue.not_an_integer": { en: "Use a whole number.", fr: "Utilisez un nombre entier." },
  "issue.wrong_type": { en: "Not the right kind of value.", fr: "Ce n'est pas le bon type de valeur." },
  "issue.unknown_option": { en: "Choose one of the options.", fr: "Choisissez une des options." },
  "issue.unknown_time_zone": { en: "Unknown time zone.", fr: "Fuseau horaire inconnu." },
  "issue.unknown_key": { en: "This key does not exist here.", fr: "Cette clé n'existe pas ici." },
  "issue.bad_key_path": { en: "A {{ }} is not written right.", fr: "Un {{ }} est mal écrit." },
  "issue.list_operator": {
    en: "A list can only use contains, does not contain, is empty or is not empty.",
    fr: "Une liste ne peut utiliser que « contient », « ne contient pas », « est vide » ou « n'est pas vide ».",
  },
  "issue.bad_operator": { en: "Unknown comparison.", fr: "Comparaison inconnue." },
  "issue.invalid": { en: "Not valid.", fr: "Non valide." },

  // Statuses (shared elements): never shown by colour alone
  "status.complete": { en: "Complete", fr: "Complet" },
  "status.draft": { en: "Draft", fr: "Brouillon" },
  "status.invalid": { en: "Invalid", fr: "Invalide" },
  "status.running": { en: "Running", fr: "En cours" },
  "status.succeeded": { en: "Succeeded", fr: "Réussi" },
  "status.partial": { en: "Partial", fr: "Partiel" },
  "status.failed": { en: "Failed", fr: "Échec" },
  "status.stopped": { en: "Stopped", fr: "Arrêté" },
  "status.active": { en: "Active", fr: "Actif" },
  "status.disabled": { en: "Disabled", fr: "Désactivé" },
  "status.banned": { en: "Banned", fr: "Banni" },
  "status.unconfirmed": { en: "Unconfirmed", fr: "Non confirmé" },
  "status.connected": { en: "Connected", fr: "Connecté" },
  "status.notConnected": { en: "Not connected", fr: "Non connecté" },
  "status.accessLost": { en: "Access lost", fr: "Accès perdu" },
  "status.enabled": { en: "Enabled", fr: "Activé" },
  "status.on": { en: "On", fr: "Activé" },
  "status.off": { en: "Off", fr: "Désactivé" },
  "status.paused": { en: "Paused: {reason}", fr: "En pause : {reason}" },

  // Auth layout
  "auth.tagline": { en: "When something happens, AREA does the rest.", fr: "Quand quelque chose se passe, AREA fait le reste." },
  "auth.intro": {
    en: "Connect GitHub, Gmail, Google Calendar, Discord and Spotify. Build a workflow once; it runs while you are away.",
    fr: "Connectez GitHub, Gmail, Google Agenda, Discord et Spotify. Créez un workflow une fois ; il tourne pendant votre absence.",
  },
  "auth.footer": { en: "Epitech AREA project · 2026", fr: "Projet AREA Epitech · 2026" },

  // SCR-01 Sign in
  "signin.title": { en: "Sign in", fr: "Connexion" },
  "signin.newHere": { en: "New to AREA?", fr: "Nouveau sur AREA ?" },
  "signin.create": { en: "Create an account", fr: "Créer un compte" },
  "signin.username": { en: "Username", fr: "Nom d'utilisateur" },
  "signin.password": { en: "Password", fr: "Mot de passe" },
  "signin.forgot": { en: "Forgot password?", fr: "Mot de passe oublié ?" },
  "signin.submit": { en: "Sign in", fr: "Se connecter" },
  "signin.submitting": { en: "Signing in…", fr: "Connexion en cours…" },
  "signin.or": { en: "or", fr: "ou" },
  "signin.google": { en: "Sign in with Google", fr: "Se connecter avec Google" },
  "signin.passkey": { en: "Sign in with a passkey", fr: "Se connecter avec une clé d'accès" },
  "signin.passkeyUnavailable": { en: "Passkeys are not available on this server yet.", fr: "Les clés d'accès ne sont pas encore disponibles sur ce serveur." },
  "signin.passwordChanged": { en: "Your password was changed. Sign in with the new one.", fr: "Votre mot de passe a été modifié. Connectez-vous avec le nouveau." },
  "signin.sendNew": { en: "Send a new link", fr: "Envoyer un nouveau lien" },

  // SCR-02 Register
  "register.title": { en: "Create your account", fr: "Créez votre compte" },
  "register.already": { en: "Already have one?", fr: "Vous avez déjà un compte ?" },
  "register.username": { en: "Username", fr: "Nom d'utilisateur" },
  "register.usernameHint": {
    en: "3 to 30 characters: letters, digits, _, . and -. Not case-sensitive.",
    fr: "De 3 à 30 caractères : lettres, chiffres, _, . et -. Sans distinction de casse.",
  },
  "register.email": { en: "Email", fr: "Adresse e-mail" },
  "register.emailHint": { en: "We send a link to confirm it.", fr: "Nous envoyons un lien pour la confirmer." },
  "register.password": { en: "Password", fr: "Mot de passe" },
  "register.passwordHint": {
    en: "At least 12 characters. Any characters, spaces too. Not one of the most common passwords.",
    fr: "Au moins 12 caractères. Tous caractères, espaces compris. Pas un des mots de passe les plus courants.",
  },
  "reason.password.too_short": { en: "Too short: at least 12 characters", fr: "Trop court : au moins 12 caractères" },
  "register.submit": { en: "Create account", fr: "Créer le compte" },
  "register.submitting": { en: "Creating…", fr: "Création…" },
  "register.footnote": {
    en: "Your account uses the language of this page. You can change it later in Account.",
    fr: "Votre compte utilise la langue de cette page. Vous pourrez la changer plus tard dans Compte.",
  },

  // SCR-03 Check your email (and the resend form)
  "checkEmail.title": { en: "Check your email", fr: "Vérifiez vos e-mails" },
  "checkEmail.sent": {
    en: "We sent a link to **{email}**. Open it within **24 hours** to confirm your account. The email can take a few minutes to arrive; check your spam folder too.",
    fr: "Nous avons envoyé un lien à **{email}**. Ouvrez-le dans les **24 heures** pour confirmer votre compte. L'e-mail peut mettre quelques minutes à arriver ; pensez à vérifier vos indésirables.",
  },
  "checkEmail.sentAnon": {
    en: "We sent a link to your address. Open it within **24 hours** to confirm your account. The email can take a few minutes to arrive; check your spam folder too.",
    fr: "Nous avons envoyé un lien à votre adresse. Ouvrez-le dans les **24 heures** pour confirmer votre compte. L'e-mail peut mettre quelques minutes à arriver ; pensez à vérifier vos indésirables.",
  },
  "checkEmail.back": { en: "Back to sign in", fr: "Retour à la connexion" },
  "checkEmail.noEmail": { en: "No email?", fr: "Pas reçu d'e-mail ?" },
  "checkEmail.noEmailHint": {
    en: "Ask for a new link. For privacy, the answer is the same whether or not an account uses this address.",
    fr: "Demandez un nouveau lien. Par confidentialité, la réponse est la même qu'un compte utilise cette adresse ou non.",
  },
  "checkEmail.email": { en: "Email", fr: "Adresse e-mail" },
  "checkEmail.send": { en: "Send a new link", fr: "Envoyer un nouveau lien" },
  "checkEmail.sending": { en: "Sending…", fr: "Envoi…" },
  "checkEmail.resent": {
    en: "If an account waits for confirmation at this address, a new link is on its way.",
    fr: "Si un compte attend une confirmation à cette adresse, un nouveau lien est en route.",
  },

  // SCR-04 Confirm account
  "confirm.title": { en: "Confirm account", fr: "Confirmer le compte" },
  "confirm.intro": {
    en: "Opened from the email link (/confirm?token=…). The page posts the token, then shows one of these results.",
    fr: "Ouvert depuis le lien de l'e-mail. La page envoie le jeton, puis affiche le résultat.",
  },
  "confirm.checking": { en: "Checking your link…", fr: "Vérification de votre lien…" },
  "confirm.checkingHint": { en: "This takes a second.", fr: "Cela prend une seconde." },
  "confirm.doneTitle": { en: "Your account is confirmed", fr: "Votre compte est confirmé" },
  "confirm.doneHint": { en: "You can sign in now.", fr: "Vous pouvez vous connecter maintenant." },
  "confirm.alreadyTitle": { en: "Already confirmed", fr: "Déjà confirmé" },
  "confirm.alreadyHint": { en: "This account was confirmed before. You can sign in.", fr: "Ce compte a déjà été confirmé. Vous pouvez vous connecter." },
  "confirm.expiredTitle": { en: "This link has expired", fr: "Ce lien a expiré" },
  "confirm.expiredHint": { en: "Links last 24 hours. Ask for a new one.", fr: "Les liens sont valables 24 heures. Demandez-en un nouveau." },
  "confirm.invalidTitle": { en: "This link is not valid", fr: "Ce lien n'est pas valide" },
  "confirm.invalidHint": {
    en: "Check that you opened the whole link from the latest email.",
    fr: "Vérifiez que vous avez ouvert le lien complet du dernier e-mail.",
  },
  "confirm.signIn": { en: "Sign in", fr: "Se connecter" },
  "confirm.back": { en: "Back to sign in", fr: "Retour à la connexion" },

  // SCR-05 Forgot password
  "forgot.title": { en: "Forgot your password?", fr: "Mot de passe oublié ?" },
  "forgot.intro": {
    en: "Enter your email. We send a link to choose a new password, and the email also reminds you of your username.",
    fr: "Saisissez votre adresse e-mail. Nous envoyons un lien pour choisir un nouveau mot de passe ; l'e-mail vous rappelle aussi votre nom d'utilisateur.",
  },
  "forgot.email": { en: "Email", fr: "Adresse e-mail" },
  "forgot.submit": { en: "Send the link", fr: "Envoyer le lien" },
  "forgot.submitting": { en: "Sending…", fr: "Envoi…" },
  "forgot.done": {
    en: "If an account uses this address, we sent a link. It lasts 1 hour.",
    fr: "Si un compte utilise cette adresse, nous avons envoyé un lien. Il est valable 1 heure.",
  },

  // SCR-06 New password
  "reset.title": { en: "Choose a new password", fr: "Choisissez un nouveau mot de passe" },
  "reset.intro": { en: "Opened from the reset email (/reset-password?token=…).", fr: "Ouvert depuis l'e-mail de réinitialisation (/reset-password?token=…)." },
  "reset.signedOut": {
    en: "Every device signed in to your account will be signed out.",
    fr: "Tous les appareils connectés à votre compte seront déconnectés.",
  },
  "reset.password": { en: "New password", fr: "Nouveau mot de passe" },
  "reset.submit": { en: "Change password", fr: "Modifier le mot de passe" },
  "reset.expiredNote": { en: "If the link expired or was already used:", fr: "Si le lien a expiré ou a déjà été utilisé :" },
  "reset.expired": { en: "This link has expired or was already used.", fr: "Ce lien a expiré ou a déjà été utilisé." },
  "reset.askNew": { en: "Ask for a new one", fr: "En demander un nouveau" },

  // SCR-08 Workflows
  "workflows.title": { en: "Workflows", fr: "Workflows" },
  "workflows.summary": { en: "{total} workflows · {on} on", fr: "{total} workflows · {on} activés" },
  "workflows.import": { en: "Import JSON", fr: "Importer du JSON" },
  "workflows.new": { en: "New workflow", fr: "Nouveau workflow" },
  "workflows.colName": { en: "Name", fr: "Nom" },
  "workflows.colTrigger": { en: "Trigger", fr: "Déclencheur" },
  "workflows.colStatus": { en: "Status", fr: "Statut" },
  "workflows.colLastRun": { en: "Last run", fr: "Dernière exécution" },
  "workflows.colOn": { en: "On", fr: "Activé" },
  "workflows.colActions": { en: "Actions", fr: "Actions" },
  "workflows.empty": { en: "No workflow yet", fr: "Aucun workflow pour le moment" },
  "workflows.emptyHint": { en: "Start from scratch or from a template.", fr: "Partez de zéro ou d'un modèle." },
  "workflows.emptyMobile": { en: "Create workflows on the web.", fr: "Créez vos workflows sur le web." },
  "workflows.browseTemplates": { en: "Browse templates", fr: "Parcourir les modèles" },
  "workflows.more": { en: "More", fr: "Plus" },
  "workflows.edit": { en: "Open in the builder", fr: "Ouvrir dans l'éditeur" },
  "workflows.history": { en: "Run history", fr: "Historique des exécutions" },
  "workflows.runNow": { en: "Run now", fr: "Exécuter maintenant" },
  "workflows.runStarting": { en: "Starting…", fr: "Démarrage…" },
  "workflows.neverRun": { en: "Never run", fr: "Jamais exécuté" },
  "workflows.deleteTitle": { en: "Delete “{name}”?", fr: "Supprimer « {name} » ?" },
  "workflows.deleteBody": {
    en: "The workflow is deleted for good. Its run records are kept.",
    fr: "Le workflow est supprimé définitivement. Son historique d'exécutions est conservé.",
  },
  "workflows.reasonValid": { en: "Not valid: fix its errors first", fr: "Non valide : corrigez d'abord ses erreurs" },
  "workflows.reasonService": { en: "Not complete: {service} is not connected", fr: "Incomplet : {service} n'est pas connecté" },
  "workflows.reasonFields": { en: "Not complete: some fields are empty", fr: "Incomplet : certains champs sont vides" },
  "workflows.reasonRefused": { en: "Not complete: {reason}", fr: "Incomplet : {reason}" },
  "workflows.switchOn": { en: "On", fr: "Activé" },
  "workflows.switchRefused": { en: "Could not switch on.", fr: "Impossible d'activer." },
  "workflows.runRefused": { en: "Could not run this workflow.", fr: "Impossible d'exécuter ce workflow." },
  "workflows.missingCount": { en: "{count} missing field", fr: "{count} champ manquant" },
  "workflows.errorsCount": { en: "{count} errors", fr: "{count} erreurs" },
  "workflows.missingCountMany": { en: "{count} missing fields", fr: "{count} champs manquants" },
  "workflows.lost": { en: "{service} access was lost.", fr: "L'accès à {service} a été perdu." },
  "workflows.pausedOne": { en: "is paused until you reconnect.", fr: "est en pause jusqu'à la reconnexion." },
  "workflows.pausedMany": { en: "are paused until you reconnect.", fr: "sont en pause jusqu'à la reconnexion." },
  "workflows.reconnect": { en: "Reconnect {service}", fr: "Reconnecter {service}" },
  "workflows.pausedReconnect": { en: "Paused: reconnect {service}", fr: "En pause : reconnectez {service}" },
  "time.today": { en: "Today, {time}", fr: "Aujourd'hui, {time}" },
  "time.yesterday": { en: "Yesterday, {time}", fr: "Hier, {time}" },

  // SCR-09 Builder (the fixed MVP form, until the node editor exists)
  "builder.new": { en: "New workflow", fr: "Nouveau workflow" },
  "builder.namePlaceholder": { en: "Name this workflow", fr: "Nommer ce workflow" },
  "builder.notSaved": { en: "Not saved", fr: "Non enregistré" },
  "builder.triggerLead": {
    en: "Every workflow starts with one: an Action of a service, or a time block.",
    fr: "Chaque workflow commence par un déclencheur : une action d'un service, ou un bloc temporel.",
  },
  "builder.pickerLead": {
    en: "What starts the workflow: an Action of a service, or a time block. Click one to add it.",
    fr: "Ce qui démarre le workflow : une action d'un service, ou un bloc temporel. Cliquez pour l'ajouter.",
  },
  "builder.search": { en: "Search services and actions", fr: "Rechercher services et actions" },
  "builder.name": { en: "Name", fr: "Nom" },
  "builder.saved": { en: "Workflow saved.", fr: "Workflow enregistré." },
  "builder.when": { en: "When", fr: "Quand" },
  "builder.every": { en: "Every", fr: "Toutes les" },
  "builder.unit": { en: "Unit", fr: "Unité" },
  "builder.timeZone": { en: "Time zone", fr: "Fuseau horaire" },
  "builder.firstMessage": { en: "First message", fr: "Premier message" },
  "builder.secondMessage": { en: "Second message", fr: "Deuxième message" },
  "builder.discordThen": { en: "Then send to Discord", fr: "Puis envoyer sur Discord" },
  "builder.keysHint": { en: "Keys you can use, as typed: {keys}", fr: "Clés utilisables, à saisir telles quelles : {keys}" },
  "builder.keysHintSecond": {
    en: "Keys you can use, as typed: {keys}, {{ first_message.message_id }}",
    fr: "Clés utilisables, à saisir telles quelles : {keys}, {{ first_message.message_id }}",
  },
  "builder.if": { en: "If", fr: "Si" },
  "builder.the": { en: "The", fr: "La" },
  "builder.comparison": { en: "Comparison", fr: "Comparaison" },
  "builder.value": { en: "Value", fr: "Valeur" },
  "builder.valueHint": {
    en: "A weekday is monday to sunday; a date is like 2026-12-31.",
    fr: "Un jour est de lundi à dimanche ; une date ressemble à 2026-12-31.",
  },
  "builder.cannotEdit": {
    en: "This workflow was made outside this page and cannot be edited here. Switch it on or off, or delete it, from the workflows list.",
    fr: "Ce workflow a été créé en dehors de cette page et ne peut pas être modifié ici. Activez-le, désactivez-le ou supprimez-le depuis la liste des workflows.",
  },
  "builder.connect": { en: "Connect {service}", fr: "Connecter {service}" },
  "builder.leaveTitle": { en: "Leave without saving?", fr: "Quitter sans enregistrer ?" },
  "builder.leaveBody": { en: "Your changes to “{name}” will be lost.", fr: "Vos modifications de « {name} » seront perdues." },
  "builder.stay": { en: "Stay", fr: "Rester" },
  "builder.leave": { en: "Leave without saving", fr: "Quitter sans enregistrer" },
  "builder.problems": { en: "Problems", fr: "Problèmes" },
  "builder.toggle": { en: "On", fr: "Activé" },
  "builder.startHint": {
    en: "Start with a trigger: the event that starts this workflow.",
    fr: "Commencez par un déclencheur : l'événement qui lance ce workflow.",
  },
  "builder.addTrigger": { en: "Add a trigger", fr: "Ajouter un déclencheur" },
  "builder.addReaction": { en: "Add a reaction", fr: "Ajouter une réaction" },
  "builder.addNode": { en: "Add a node", fr: "Ajouter un nœud" },
  "builder.reactionHint": { en: "A service action that runs after this node.", fr: "Une action de service exécutée après ce nœud." },
  "builder.conditionHint": { en: "Only one per workflow.", fr: "Une seule par workflow." },
  "builder.chooseService": { en: "Choose a service", fr: "Choisir un service" },
  "builder.connectService": { en: "Connect", fr: "Connecter" },
  "builder.disabled": { en: "Disabled on this server", fr: "Désactivé sur ce serveur" },
  "builder.unsaved": { en: "Unsaved changes", fr: "Modifications non enregistrées" },
  "builder.savedAt": { en: "Saved {time}", fr: "Enregistré à {time}" },
  "builder.copyJson": { en: "Copy JSON", fr: "Copier le JSON" },
  "builder.copied": { en: "JSON copied.", fr: "JSON copié." },
  "builder.pasted": { en: "Workflow pasted. Save to keep it.", fr: "Workflow collé. Enregistrez pour le garder." },
  "builder.pasteInvalid": { en: "The clipboard does not hold a workflow the editor can draw.", fr: "Le presse-papiers ne contient pas un workflow que l'éditeur peut afficher." },
  "builder.pasteTitle": { en: "Replace the workflow?", fr: "Remplacer le workflow ?" },
  "builder.pasteBody": { en: "The workflow on screen has changes that are not saved. Pasting replaces them.", fr: "Le workflow affiché a des modifications non enregistrées. Coller les remplace." },
  "builder.paste": { en: "Replace", fr: "Remplacer" },
  "builder.required": { en: "Required", fr: "Obligatoire" },
  "builder.continueOnFailure": { en: "Continue if this step fails", fr: "Continuer si cette étape échoue" },
  "builder.remove": { en: "Remove this node", fr: "Supprimer ce nœud" },
  "builder.removeTitle": { en: "Remove this condition?", fr: "Supprimer cette condition ?" },
  "builder.removeBody": { en: "Its then and else steps are removed too.", fr: "Ses étapes then et else sont supprimées aussi." },
  "builder.removeConfirm": { en: "Remove", fr: "Supprimer" },
  "builder.change": { en: "Change", fr: "Changer" },
  "builder.matchAll": { en: "All tests pass", fr: "Tous les tests passent" },
  "builder.matchAny": { en: "Any test passes", fr: "Un test au moins passe" },
  "builder.tests": { en: "Tests", fr: "Tests" },
  "builder.testN": { en: "Test {n}", fr: "Test {n}" },
  "builder.addTest": { en: "Add a test", fr: "Ajouter un test" },
  "builder.removeTest": { en: "Remove test", fr: "Supprimer le test" },
  "builder.compareTo": { en: "Compare to", fr: "Comparer à" },
  "builder.parameters": { en: "Parameters", fr: "Paramètres" },
  "builder.settings": { en: "Settings", fr: "Réglages" },
  "builder.noParameters": { en: "No parameters.", fr: "Aucun paramètre." },
  "builder.dataBefore": { en: "Data from earlier nodes", fr: "Données des nœuds précédents" },
  "builder.pickField": { en: "Choose a field, then a key to insert it.", fr: "Choisissez un champ, puis une clé à insérer." },
  "builder.noKeys": { en: "No data before this node yet.", fr: "Aucune donnée avant ce nœud pour l'instant." },
  "builder.show": { en: "Show", fr: "Afficher" },
  "builder.condition": { en: "Condition", fr: "Condition" },
  "builder.then": { en: "then", fr: "alors" },
  "builder.else": { en: "else", fr: "sinon" },
  "builder.oneLine": { en: "One value per line.", fr: "Une valeur par ligne." },

  // Fixed options of the MVP form
  "unit.minutes": { en: "minutes", fr: "minutes" },
  "unit.hours": { en: "hours", fr: "heures" },
  "unit.days": { en: "days", fr: "jours" },
  "unit.months": { en: "months", fr: "mois" },
  "unit.years": { en: "years", fr: "années" },
  "clock.time": { en: "time", fr: "heure" },
  "clock.date": { en: "date", fr: "date" },
  "clock.weekday": { en: "weekday", fr: "jour de la semaine" },
  "op.is": { en: "is", fr: "est" },
  "op.is_not": { en: "is not", fr: "n'est pas" },
  "op.contains": { en: "contains", fr: "contient" },
  "op.does_not_contain": { en: "does not contain", fr: "ne contient pas" },
  "op.starts_with": { en: "starts with", fr: "commence par" },
  "op.ends_with": { en: "ends with", fr: "se termine par" },
  "op.is_empty": { en: "is empty", fr: "est vide" },
  "op.is_not_empty": { en: "is not empty", fr: "n'est pas vide" },

  // SCR-10 Run history
  "runs.title": { en: "Run history", fr: "Historique des exécutions" },
  "runs.subtitle": { en: "{name} · most recent first, 20 a page", fr: "{name} · les plus récentes d'abord, 20 par page" },
  "runs.colWhen": { en: "When", fr: "Date" },
  "runs.colTrigger": { en: "Triggered by", fr: "Déclenché par" },
  "runs.colOutcome": { en: "Outcome", fr: "Résultat" },
  "runs.colDuration": { en: "Duration", fr: "Durée" },
  "runs.open": { en: "Open", fr: "Ouvrir" },
  "runs.empty": { en: "This workflow has not run yet.", fr: "Ce workflow n'a pas encore été exécuté." },
  "runs.emptyPage": { en: "No run on this page.", fr: "Aucune exécution sur cette page." },
  "runs.seconds": { en: "{seconds} s", fr: "{seconds} s" },
  "runs.page": { en: "Page {page}", fr: "Page {page}" },

  // SCR-11 Run
  "run.title": { en: "Run", fr: "Exécution" },
  "run.triggered": { en: "Triggered by {trigger} · lasted {duration}", fr: "Déclenché par {trigger} · durée {duration}" },
  "run.reload": { en: "Reload", fr: "Recharger" },
  "run.allRuns": { en: "All runs of this workflow", fr: "Toutes les exécutions de ce workflow" },
  "run.stepSucceeded": { en: "Succeeded", fr: "Réussi" },
  "run.stepFailed": { en: "Failed", fr: "Échec" },
  "run.stepNotRun": { en: "Skipped: not on the branch followed", fr: "Ignoré : pas sur la branche suivie" },
  "run.thenBranch": { en: "followed the then branch", fr: "a suivi la branche « alors »" },
  "run.elseBranch": { en: "followed the else branch", fr: "a suivi la branche « sinon »" },
  "run.dataNote": {
    en: "The data each step received and published is not kept: only what ran, when, and any error.",
    fr: "Les données reçues et publiées par chaque étape ne sont pas conservées : seulement ce qui a été exécuté, quand, et toute erreur.",
  },
  "run.running": { en: "In progress", fr: "En cours" },
  "run.trigger": { en: "Trigger", fr: "Déclencheur" },
  "run.condition": { en: "Condition", fr: "Condition" },
  "run.partialOne": { en: "Partial: {count} step failed", fr: "Partiel : {count} étape en échec" },
  "run.partialMany": { en: "Partial: {count} steps failed", fr: "Partiel : {count} étapes en échec" },

  // SCR-13 Services
  "services.title": { en: "Services", fr: "Services" },
  "services.subtitle": {
    en: "Connect a service to use its Actions and REActions in your workflows. AREA only asks for the permissions they need.",
    fr: "Connectez un service pour utiliser ses actions et réactions dans vos workflows. AREA ne demande que les autorisations nécessaires.",
  },
  "services.connectedAs": { en: "Connected as {account}", fr: "Connecté en tant que {account}" },
  "services.alwaysAvailable": { en: "Always available", fr: "Toujours disponible" },
  "services.disabledByAdmin": { en: "Disabled by an admin", fr: "Désactivé par un administrateur" },
  "services.connect": { en: "Connect", fr: "Connecter" },
  "services.reconnect": { en: "Reconnect", fr: "Reconnecter" },
  "services.disconnect": { en: "Disconnect", fr: "Déconnecter" },
  "services.details": { en: "Details", fr: "Détails" },
  "services.actions": { en: "Actions", fr: "Actions" },
  "services.reactions": { en: "REActions", fr: "REActions" },
  "services.timeBlockNote": {
    en: "Start a workflow at a time, or every few minutes, days or weeks. Needs no connection.",
    fr: "Démarrez un workflow à une heure donnée, ou toutes les quelques minutes, jours ou semaines. Ne nécessite aucune connexion.",
  },
  "services.connected": { en: "{name} is connected.", fr: "{name} est connecté." },
  "services.disconnectTitle": { en: "Disconnect {name}?", fr: "Déconnecter {name} ?" },
  "services.disconnectBody": { en: "The workflows using {name} will be switched off.", fr: "Les workflows utilisant {name} seront désactivés." },
  "services.disconnected": { en: "{name} disconnected.", fr: "{name} déconnecté." },
  "services.switchedOff": { en: "These workflows were switched off:", fr: "Ces workflows ont été désactivés :" },
  "services.revokeFailed": {
    en: "Remove AREA in {name}’s settings: the server could not do it.",
    fr: "Retirez AREA dans les paramètres de {name} : le serveur n'a pas pu le faire.",
  },
  "services.accessLostShort": { en: "Access lost: reconnect", fr: "Accès perdu : reconnecter" },
  "services.back": { en: "Services", fr: "Services" },
  "services.accessLost": {
    en: "Access to {name} was lost. Workflows using it are paused until you reconnect.",
    fr: "L'accès à {name} a été perdu. Les workflows qui l'utilisent sont en pause jusqu'à votre reconnexion.",
  },
  "services.lostOn": { en: "Access to {name} was lost.", fr: "L'accès à {name} a été perdu." },
  "services.pausedOne": { en: "1 workflow is paused until you reconnect.", fr: "1 workflow est en pause jusqu'à votre reconnexion." },
  "services.pausedMany": { en: "{count} workflows are paused until you reconnect.", fr: "{count} workflows sont en pause jusqu'à votre reconnexion." },
  "services.pausedNone": { en: "Reconnect to use it in your workflows.", fr: "Reconnectez-le pour l'utiliser dans vos workflows." },
  "services.connectedAsShort": { en: "Connected as", fr: "Connecté en tant que" },
  "services.triggers": { en: "Actions: what can start a workflow", fr: "Actions : ce qui peut démarrer un workflow" },
  "services.reactionsTitle": { en: "REActions: what a workflow can do", fr: "REActions : ce qu'un workflow peut faire" },
  "services.publishes": { en: "Publishes:", fr: "Publie :" },
  "services.fields": { en: "Fields:", fr: "Champs :" },
  "services.required": { en: "(required)", fr: "(obligatoire)" },
  "services.webhook": { en: "webhook", fr: "webhook" },
  "services.polling": { en: "polling · every {minutes} min", fr: "interrogation · toutes les {minutes} min" },
  "services.clock": { en: "clock", fr: "horloge" },
  "services.push": { en: "push", fr: "push" },

  // SCR-12 Notices (not connected to the server yet)
  "notices.title": { en: "Notices", fr: "Notifications" },
  "notices.newCount": { en: "{count} new", fr: "{count} nouvelles" },
  "notices.empty": { en: "Nothing to report.", fr: "Rien à signaler." },
  "notices.openRun": { en: "Open the run", fr: "Ouvrir l'exécution" },
  "notices.reconnect": { en: "Reconnect", fr: "Reconnecter" },
  "notices.dismiss": { en: "Dismiss", fr: "Ignorer" },
  "notices.note": { en: "At sign-in, new notices are shown first.", fr: "À la connexion, les nouvelles notifications sont affichées en premier." },

  // SCR-15 Templates (not connected to the server yet)
  "templates.title": { en: "Templates", fr: "Modèles" },
  "templates.subtitle": {
    en: "Start from a ready-made workflow. Using one opens the builder; nothing is saved until you save.",
    fr: "Partez d'un workflow prêt à l'emploi. L'utiliser ouvre l'éditeur ; rien n'est enregistré tant que vous ne sauvegardez pas.",
  },
  "templates.use": { en: "Use this template", fr: "Utiliser ce modèle" },
  "templates.yours": { en: "Yours", fr: "Le vôtre" },

  // SCR-16 Import a workflow (not connected to the server yet)
  "import.title": { en: "Import a workflow", fr: "Importer un workflow" },
  "import.intro": {
    en: "Paste a workflow copied with “Copy JSON”. It is imported switched off, and opens in the builder, where you can rename it before saving.",
    fr: "Collez un workflow copié avec « Copier le JSON ». Il est importé désactivé et s'ouvre dans l'éditeur, où vous pouvez le renommer avant de l'enregistrer.",
  },
  "import.label": { en: "Workflow JSON", fr: "JSON du workflow" },
  "import.submit": { en: "Import", fr: "Importer" },
  "import.formatTitle": { en: "The format", fr: "Le format" },
  "import.formatText": {
    en: "A JSON document with version, name, the trigger and its nodes. Services, Actions and REActions are named by their ids; tokens and accounts are never part of it.",
    fr: "Un document JSON avec version, nom, déclencheur et nœuds. Services, actions et réactions sont désignés par leur identifiant ; jetons et comptes n'en font jamais partie.",
  },

  // SCR-17 Account
  "account.title": { en: "Account", fr: "Compte" },
  "account.details": { en: "Your details", fr: "Vos informations" },
  "account.username": { en: "Username", fr: "Nom d'utilisateur" },
  "account.email": { en: "Email", fr: "Adresse e-mail" },
  "account.role": { en: "Role", fr: "Rôle" },
  "account.roleAdmin": { en: "Admin", fr: "Administrateur" },
  "account.roleUser": { en: "User", fr: "Utilisateur" },
  "account.password": { en: "Password", fr: "Mot de passe" },
  "account.passwordSet": { en: "Set", fr: "Défini" },
  "account.languageTitle": { en: "Language", fr: "Langue" },
  "account.languageNote": {
    en: "Used on every screen and in the emails AREA sends you.",
    fr: "Utilisée sur chaque écran et dans les e-mails envoyés par AREA.",
  },
  "account.signingIn": { en: "Signing in", fr: "Connexion" },
  "account.google": { en: "Google", fr: "Google" },
  "account.linkedTo": { en: "Linked to {email}", fr: "Lié à {email}" },
  "account.notLinked": { en: "Not linked", fr: "Non lié" },
  "account.linkGoogle": { en: "Link Google", fr: "Lier Google" },
  "account.linked": { en: "Linked", fr: "Lié" },
  "account.googleLinked": { en: "Google is linked. You can now sign in with Google.", fr: "Google est lié. Vous pouvez maintenant vous connecter avec Google." },
  "account.passkeys": { en: "Passkeys", fr: "Clés d'accès" },
  "account.passkeysCount": { en: "{count} passkeys · sign in without a password", fr: "{count} clés d'accès · connexion sans mot de passe" },
  "account.managePasskeys": { en: "Manage passkeys", fr: "Gérer les clés d'accès" },
  "account.signOutTitle": { en: "Sign out", fr: "Se déconnecter" },
  "account.signOutNote": { en: "Signs out this device only.", fr: "Déconnecte cet appareil uniquement." },
  "account.deleteTitle": { en: "Delete my account", fr: "Supprimer mon compte" },
  "account.deleteNote": {
    en: "Deletes your workflows, templates, connections and run records. This cannot be undone.",
    fr: "Supprime vos workflows, modèles, connexions et historiques d'exécution. Cette action est irréversible.",
  },

  // SCR-18 Passkeys
  "passkeys.title": { en: "Passkeys", fr: "Clés d'accès" },
  "passkeys.subtitle": {
    en: "Sign in with your fingerprint, face or device PIN instead of a password. {used} of 10 used, {left} left.",
    fr: "Connectez-vous avec votre empreinte, votre visage ou le code de votre appareil au lieu d'un mot de passe. {used} sur 10 utilisées, {left} restantes.",
  },
  "passkeys.add": { en: "Add a passkey", fr: "Ajouter une clé d'accès" },
  "passkeys.colName": { en: "Name", fr: "Nom" },
  "passkeys.colAdded": { en: "Added", fr: "Ajoutée le" },
  "passkeys.colLastUsed": { en: "Last used", fr: "Dernière utilisation" },
  "passkeys.remove": { en: "Remove", fr: "Retirer" },
  "passkeys.never": { en: "Never", fr: "Jamais" },
  "passkeys.empty": { en: "No passkey yet", fr: "Aucune clé d'accès pour le moment" },
  "passkeys.emptyHint": {
    en: "A passkey is a key stored on your device that signs you in without a password.",
    fr: "Une clé d'accès est une clé stockée sur votre appareil qui vous connecte sans mot de passe.",
  },
  "passkeys.unsupported": {
    en: "Your device does not support passkeys, or you cancelled the prompt.",
    fr: "Votre appareil ne prend pas en charge les clés d'accès, ou vous avez annulé.",
  },
  "passkeys.limit": { en: "You have reached the limit of 10 passkeys.", fr: "Vous avez atteint la limite de 10 clés d'accès." },
  "passkeys.duplicate": { en: "This passkey is already registered.", fr: "Cette clé d'accès est déjà enregistrée." },
  "passkeys.nameTitle": { en: "Name this passkey", fr: "Nommez cette clé d'accès" },
  "passkeys.nameLabel": { en: "Name", fr: "Nom" },
  "passkeys.nameHint": {
    en: "So you can tell your passkeys apart, for example “Laptop” or “Phone”.",
    fr: "Pour distinguer vos clés, par exemple « Ordinateur » ou « Téléphone ».",
  },
  "passkeys.continue": { en: "Continue", fr: "Continuer" },
  "passkeys.removeTitle": { en: "Remove “{name}”?", fr: "Retirer « {name} » ?" },
  "passkeys.removeBody": { en: "You will not be able to sign in with it any more.", fr: "Vous ne pourrez plus vous connecter avec elle." },

  // SCR-19 to SCR-22 Admin
  "admin.area": { en: "Admin area", fr: "Espace administrateur" },
  "admin.users.title": { en: "Users", fr: "Utilisateurs" },
  "admin.users.search": { en: "Search by username or email", fr: "Rechercher par nom d'utilisateur ou e-mail" },
  "admin.users.colUsername": { en: "Username", fr: "Nom d'utilisateur" },
  "admin.users.colEmail": { en: "Email", fr: "Adresse e-mail" },
  "admin.users.colState": { en: "State", fr: "État" },
  "admin.users.colRole": { en: "Role", fr: "Rôle" },
  "admin.users.colCreated": { en: "Created", fr: "Créé le" },
  "admin.users.empty": { en: "No user matches “{query}”.", fr: "Aucun utilisateur ne correspond à « {query} »." },
  "admin.services.title": { en: "Services", fr: "Services" },
  "admin.services.subtitle": {
    en: "Admin area · disabling a service stops every workflow that uses it",
    fr: "Espace administrateur · désactiver un service arrête chaque workflow qui l'utilise",
  },
  "admin.services.colService": { en: "Service", fr: "Service" },
  "admin.services.colState": { en: "State", fr: "État" },
  "admin.services.colUsing": { en: "Workflows using it", fr: "Workflows qui l'utilisent" },
  "admin.services.disable": { en: "Disable…", fr: "Désactiver…" },
  "admin.services.enable": { en: "Enable…", fr: "Activer…" },
  "admin.audit.title": { en: "Audit log", fr: "Journal d'audit" },
  "admin.audit.subtitle": { en: "Every admin action, most recent first, 20 a page", fr: "Chaque action d'administration, les plus récentes d'abord, 20 par page" },
  "admin.audit.filterAdmin": { en: "Admin", fr: "Administrateur" },
  "admin.audit.filterUser": { en: "User", fr: "Utilisateur" },
  "admin.audit.filterAction": { en: "Action", fr: "Action" },
  "admin.audit.allAdmins": { en: "All admins", fr: "Tous les administrateurs" },
  "admin.audit.allActions": { en: "All actions", fr: "Toutes les actions" },
  "admin.audit.colWhen": { en: "When", fr: "Date" },
  "admin.audit.colAdmin": { en: "Admin", fr: "Administrateur" },
  "admin.audit.colAction": { en: "Action", fr: "Action" },
  "admin.audit.colTo": { en: "To", fr: "Concerne" },
  "admin.audit.colReason": { en: "Reason", fr: "Motif" },
  "admin.audit.colRelated": { en: "Related", fr: "Liens" },
  "admin.audit.runRecords": { en: "{count} run records", fr: "{count} exécutions liées" },
  "admin.audit.empty": { en: "No entry for these filters.", fr: "Aucune entrée pour ces filtres." },
  "admin.audit.clear": { en: "Clear the filters", fr: "Effacer les filtres" },
  "admin.user.since": { en: "{email} · user since {date}", fr: "{email} · utilisateur depuis le {date}" },
  "admin.user.actions": { en: "Actions", fr: "Actions" },
  "admin.user.actionsNote": {
    en: "Each action asks for confirmation; enabling, disabling and banning ask for a reason.",
    fr: "Chaque action demande une confirmation ; activer, désactiver et bannir demandent un motif.",
  },
  "admin.user.enable": { en: "Enable", fr: "Activer" },
  "admin.user.disable": { en: "Disable", fr: "Désactiver" },
  "admin.user.ban": { en: "Ban", fr: "Bannir" },
  "admin.user.sendReset": { en: "Send a password reset email", fr: "Envoyer un e-mail de réinitialisation" },
  "admin.user.sendReminder": { en: "Send a username reminder", fr: "Envoyer un rappel de nom d'utilisateur" },
  "admin.user.auditLink": { en: "See this user in the audit log", fr: "Voir cet utilisateur dans le journal d'audit" },
  "admin.user.signInMethods": { en: "Sign-in methods", fr: "Méthodes de connexion" },
  "admin.user.password": { en: "Password", fr: "Mot de passe" },
  "admin.user.google": { en: "Google", fr: "Google" },
  "admin.user.notLinked": { en: "Not linked", fr: "Non lié" },
  "admin.user.passkeys": { en: "Passkeys", fr: "Clés d'accès" },
  "admin.user.connected": { en: "Connected services", fr: "Services connectés" },
  "admin.user.tokens": { en: "Tokens are never shown.", fr: "Les jetons ne sont jamais affichés." },
  "admin.user.workflows": { en: "Workflows", fr: "Workflows" },

  // SCR-23 Not found, and errors
  "errors.notFoundTitle": { en: "Page not found", fr: "Page introuvable" },
  "errors.notFoundText": {
    en: "This page or this item does not exist, or it is not yours.",
    fr: "Cette page ou cet élément n'existe pas, ou il ne vous appartient pas.",
  },
  "errors.goWorkflows": { en: "Go to my workflows", fr: "Aller à mes workflows" },
  "errors.signedOutTitle": { en: "You were signed out", fr: "Vous avez été déconnecté" },
  "errors.signedOutText": {
    en: "Your session ended. Sign in again and we bring you back to this page.",
    fr: "Votre session a pris fin. Reconnectez-vous et nous vous ramènerons sur cette page.",
  },
  "errors.unreachableTitle": { en: "Can’t reach the server", fr: "Impossible de joindre le serveur" },
  "errors.retry": { en: "Retry", fr: "Réessayer" },
  "errors.unreachableWeb": { en: "Check your connection and try again.", fr: "Vérifiez votre connexion et réessayez." },
  "errors.unreachableText": {
    en: "Check your connection and try again. On mobile, you can also check the server address.",
    fr: "Vérifiez votre connexion et réessayez. Sur mobile, vous pouvez aussi vérifier l'adresse du serveur.",
  },
} satisfies Record<string, Bilingual>;

// The theme the user picks: system follows the device's setting; light and dark override it. Kept on the device, like the language.
export const themes = ["system", "light", "dark"] as const;
export type Theme = (typeof themes)[number];
export const themeCookie = "area_theme";
export function isTheme(value: unknown): value is Theme {
  return typeof value === "string" && (themes as readonly string[]).includes(value);
}

export type Key = keyof typeof strings;
export type Vars = Record<string, string | number>;

export function hasKey(key: string): key is Key {
  return Object.prototype.hasOwnProperty.call(strings, key);
}

// translate gives the text of a key in a language, with {name} replaced by its value in vars.
export function translate(lang: Lang, key: Key, vars?: Vars): string {
  const text = strings[key][lang];
  return vars ? text.replace(/\{(\w+)\}/g, (match, name: string) => (name in vars ? String(vars[name]) : match)) : text;
}
