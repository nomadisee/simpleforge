package runner

type Scope string

const (
	ScopePublic Scope = "public"
	ScopeTenant Scope = "tenant"
)

type UpRequest struct {
	Scope      Scope
	All        bool
	AllTenants bool
	Version    string
	Tenant     string
	DryRun     bool
}

type DownRequest struct {
	Scope   Scope
	Version string
	Tenant  string
	DryRun  bool
}

type StatusRequest struct {
	Scope  Scope
	Tenant string
}
