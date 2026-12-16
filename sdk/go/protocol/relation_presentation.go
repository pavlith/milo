package protocol

// ResourceRelationType describes public source-owner predicate metadata.
// A family describes kinds starting with Kind+"-" (with a nonempty suffix).
// It does not change relation identity, direction or authorization.
type ResourceRelationType struct {
	Kind         string                   `json:"kind"`
	Family       bool                     `json:"family,omitempty"`
	Presentation RelationTypePresentation `json:"presentation"`
}

type RelationTypePresentation struct {
	Title           string `json:"title"`
	TitleKey        string `json:"titleKey,omitempty"`
	InverseTitle    string `json:"inverseTitle"`
	InverseTitleKey string `json:"inverseTitleKey,omitempty"`
	Icon            string `json:"icon,omitempty"`
}
