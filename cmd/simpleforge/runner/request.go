package runner

type Scope string

const (
	ScopePublic Scope = "public"
	ScopeTenant Scope = "tenant"
)

type UpRequest struct {
	Scope   Scope
	All     bool
	Version string
	Tenant  string
	Client  string
	DryRun  bool
}

type DownRequest struct {
	Scope   Scope
	Version string
	Tenant  string
	Client  string
	DryRun  bool
}

type StatusRequest struct {
	Scope  Scope
	Tenant string
	Client string
}
