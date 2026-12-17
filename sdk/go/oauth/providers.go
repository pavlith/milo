package oauth

// Provider identifiers and authorization endpoints are fixed by the SDK,
// not accepted from plugin renderers. Scopes are selected by each consumer.
type Provider struct {
	ID string
	AuthorizationURL string
	TokenURL string
	OfflineConsent bool
}

func LookupProvider(id string)(Provider,bool){
	switch id{
	case "google":
		return Provider{ID:id,AuthorizationURL:"https://accounts.google.com/o/oauth2/v2/auth",TokenURL:"https://oauth2.googleapis.com/token",OfflineConsent:true},true
	case "microsoft":
		return Provider{ID:id,AuthorizationURL:"https://login.microsoftonline.com/common/oauth2/v2.0/authorize",TokenURL:"https://login.microsoftonline.com/common/oauth2/v2.0/token"},true
	default:return Provider{},false
	}
}

func(p Provider) Config(clientID,clientSecret,redirectURI string,scopes []string)Config{
	return Config{AuthorizationURL:p.AuthorizationURL,TokenURL:p.TokenURL,ClientID:clientID,ClientSecret:clientSecret,
		RedirectURI:redirectURI,Scopes:append([]string(nil),scopes...),OfflineConsent:p.OfflineConsent}
}
