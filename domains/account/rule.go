package account

// IsAgent reports whether the role represent any agent type account
// (agent, agent admin, sub-admin agent)
func (r Role) IsAgent() bool {
	return r == RoleAgent || r == RoleAdminAgent || r == RoleSubAdminAgent
}

// IsAdmin reports whether the role represent is a super admin.
func (r Role) IsAdmin() bool {
	return r == RoleSuperAdmin
}

// IsHotel reports whether the role represent is hotel
func (r Role) IsHotel() bool {
	return r == RoleHotel
}

// IsAffiliate reports whether the role represent is affiliate
func (r Role) IsAffiliate() bool {
	return r == RoleAffiliate
}
