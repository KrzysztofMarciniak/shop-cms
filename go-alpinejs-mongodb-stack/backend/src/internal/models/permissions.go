package models

type Permission struct {
	Name        string   `bson:"name"`        // e.g. "product:add"
	Description string   `bson:"description"` // optional
	Roles       []string `bson:"roles"`       // roles this permission belongs to
}

var AllPermissions = []Permission{
	{"roles:manage", "Manage user roles", []string{"admin"}},
	{"permissions:manage", "Manage permissions", []string{"admin"}},

	{"product:add", "Add products", []string{"admin"}},
	{"product:edit", "Edit products", []string{"admin"}},
	{"product:delete", "Delete products", []string{"admin"}},

	{"review:add", "Add reviews", []string{"admin", "verified_email"}},
	{"review:edit", "Edit reviews", []string{"admin"}},
	{"review:delete", "Delete reviews", []string{"admin"}},

	{"image:upload", "Upload an image", []string{"admin", "verified_email"}},

	{"user:view:basic", "View basic user profiles", []string{"admin"}},
	{"user:view:full", "View full user profiles", []string{"admin"}},
	{"user:manage", "Manage user accounts", []string{"admin"}},
	{"user:password:reset", "Reset user passwords", []string{"admin"}},
	{"user:ban", "Ban users", []string{"admin"}},

	{"user:edit:self", "Edit own profile", []string{"admin", "verified_email"}},
}
