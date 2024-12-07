HOST=77.105.185.201
PASSWORD=12345678

migrate:
	goose -dir ./migrations postgres "user=andy dbname=trybo sslmode=disable host=${HOST} password=${PASSWORD}" up

rollback:
	goose -dir ./migrations postgres "user=andy dbname=trybo sslmode=disable host=${HOST} password=${PASSWORD}" down