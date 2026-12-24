package banking.accounts

default allow_read := false

# METADATA
# entrypoint: true
allow_read if {
	data.banking.allow_account_operation
}
