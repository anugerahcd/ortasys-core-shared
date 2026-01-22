package account

type Role int8

const (
	RoleSuperAdmin    Role = 0
	RoleHotel         Role = 1
	RoleAgent         Role = 2
	RoleAffiliate     Role = 3
	RoleVendor        Role = 4
	RoleAdminAgent    Role = 5
	RoleSubAdminAgent Role = 50
)
