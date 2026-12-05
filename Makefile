DAY ?= 01

.PHONY: new run test

new:
	@mkdir -p day$(DAY) inputs
	@cp -n template/main.go day$(DAY)/main.go
	@touch inputs/day$(DAY).txt inputs/day$(DAY)_test.txt

run:
	@go run ./day$(DAY) < inputs/day$(DAY).txt

test:
	@go run ./day$(DAY) < inputs/day$(DAY)_test.txt
