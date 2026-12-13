package handlers

// Error messages sent by several handlers. The web app matches some of them.
const (
	msgAuthenticationFailed    = "authentication_failed"
	msgConnectionError         = "connection error"
	msgAuthenticationRequired  = "authentication required"
	msgCategoryNotFound        = "category not found"
	msgPortainerUnavailable    = "Portainer not available"
	msgJDownloaderUnavailable  = "JDownloader not available"
	msgTransmissionUnavailable = "Transmission not available"
)

// credentialAPIKey is the credential field of the services that use an API key.
const credentialAPIKey = "apikey"
