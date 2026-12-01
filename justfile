
# Run a specific day ie. 01
run day:
    @go run ./{{ day }}

# Run all the days
run-all:
    @go run ./...
