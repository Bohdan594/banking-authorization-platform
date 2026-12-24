package banking_test

import data.banking

test_allows_operation_for_unblocked_account if {
	banking.allow_account_operation == true with input as {"account_blocked": false}
}

test_denies_operation_for_blocked_account if {
	banking.allow_account_operation == false with input as {"account_blocked": true}
}

test_denies_read_for_blocked_account if {
	banking.accounts.allow_read == false with input as {"account_blocked": true}
}

test_denies_transfer_for_blocked_account if {
	banking.transfers.allow_transfer == false with input as {"account_blocked": true}
}

test_allows_transfer_for_payments_member if {
	banking.transfers.allow_transfer == true with input as {"account_blocked": false, "user_id": "alice"}
}

test_denies_transfer_for_user_without_payments_group if {
	banking.transfers.allow_transfer == false with input as {"account_blocked": false, "user_id": "bob"}
}

test_denies_transfer_when_user_has_no_group_record if {
	banking.transfers.allow_transfer == false with input as {"account_blocked": false, "user_id": "unknown-user"}
}

test_transfer_depends_on_group_expiry if {
	groups := {
		"user_groups": {"alice": ["payments"]},
		"groups_valid_until": "2026-01-01T00:00:30Z",
	}
	request := {"account_blocked": false, "user_id": "alice"}
	before_expiry := time.parse_rfc3339_ns("2026-01-01T00:00:20Z")

	banking.transfers.allow_transfer == true
		with input as request
		with data.authorization_data as groups
		with time.now_ns as before_expiry

	after_expiry := time.parse_rfc3339_ns("2026-01-01T00:00:40Z")

	banking.transfers.allow_transfer == false
		with input as request
		with data.authorization_data as groups
		with time.now_ns as after_expiry
}
