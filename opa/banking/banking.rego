package banking

default allow_account_operation := false

allow_account_operation if {
	input.account_blocked == false
}

demo_bundle_version := "v2"