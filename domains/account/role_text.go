package account

func (r Role) String() string {
	switch r {
	case RoleSuperAdmin:
		return "admin"
	case RoleHotel:
		return "hotel"
	case RoleAgent:
		return "agent"
	case RoleAffiliate:
		return "affiliate"
	case RoleVendor:
		return "vendor"
	case RoleAdminAgent:
		return "admin agent"
	case RoleSubAdminAgent:
		return "sub agent"
	default:
		return "unknown"
	}
}
