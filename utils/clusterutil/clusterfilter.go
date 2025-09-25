package clusterutil

// ClusterFilter contains parameters for filtering the list of clusters
type ClusterFilter struct {
	StatusFilters      []string
	InstanceType       string
	NumNodes           int
	Region             string
	CloudProvider      string
	Stores             []string
	OutputFormat       string
	ShowingAllStatuses bool // True when --status=all is explicitly specified
	OrganizationWide   bool // True when --org flag is used
}
