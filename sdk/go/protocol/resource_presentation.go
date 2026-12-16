package protocol

// ResourceTypePresentation is public type metadata, not object metadata.
type ResourceTypePresentation struct {
	Title string `json:"title"`
	TitleKey string `json:"titleKey,omitempty"`
	Icon string `json:"icon,omitempty"`
}
