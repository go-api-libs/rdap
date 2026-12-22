.PHONY: record
# Records each call the library makes to api/interactions.json. RDAP takes no key.
record:
	go test -run '^TestRecord$$' -count=1 -v ./pkg/rdap/ -record
