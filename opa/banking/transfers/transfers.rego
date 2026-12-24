package banking.transfers

default allow_transfer := false

# METADATA
# entrypoint: true
allow_transfer if {
	data.banking.allow_account_operation
	"payments" in data.authorization_data.user_groups[input.user_id]
	groups_are_usable
}

groups_are_usable if {
	data.authorization_data.groups_source == "static"
}

groups_are_usable if {
	valid_until := time.parse_rfc3339_ns(data.authorization_data.groups_valid_until)
	time.now_ns() <= valid_until
}
