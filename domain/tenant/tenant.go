package tenant

import "simpleforge/domain/apikey"

type TenantDto struct {
	Disabled bool
	ApiKey   string
}

type Tenant struct {
	disabled bool
	apiKey   *apikey.ApiKey
}

func NewTenant(dto TenantDto) Tenant {
	apiKey := apikey.ApiKey(dto.ApiKey)

	return Tenant{
		disabled: dto.Disabled,
		apiKey:   &apiKey,
	}
}
