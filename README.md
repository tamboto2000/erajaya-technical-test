# Erajaya Technical Test

## How to run
1. Create an `.env` file at the root of this project, you can refer to `.env.example`. Make sure you set `DB_MIGRATE=true` on running the service for the first time, you can leave `DB_SSL_MODE` on `disable`
2. Build the binary with `make build` command
3. Run the PostgreSQL container by running `make docker-up` command
4. Run the binary with `./erajaya-store` command

