dc-on:
	docker-compose up -d

dc-down:
	docker-compose down

river-mg-init:
	 go install github.com/riverqueue/river/cmd/river@latest
	 river migrate-up --database-url "postgres://river:river@localhost:5445/river?sslmode=disable"