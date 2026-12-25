package models

/*
reservedPublicIDs lists the prefixes kept for tables that do not exist
yet, so no other table takes them in the meantime.
*/
func reservedPublicIDs() []PublicIDEntry {
	return []PublicIDEntry{
		{PrefixWorkspaceDomain, "reserved: workspace_domains"},
		{"brd", "reserved: brands"},
		{"lgh", "reserved: legal_holds"},
		{"ains", "reserved: app_installations"},
		{PrefixUserDevice, "reserved: user_devices"},
	}
}
