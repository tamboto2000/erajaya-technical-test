# Erajaya Technical Test

## How to run
1. Create an `.env` file at the root of this project, you can refer to `.env.example`. Make sure you set `DB_MIGRATE=true` on running the service for the first time, you can leave `DB_SSL_MODE` on `disable`
2. Build the binary with `make build` command
3. Run the PostgreSQL container and Redis running `make up` command
4. Run the binary with `./erajaya-store` command

## Test run
I have included test reports from JMeter, as well as the template file, you can see the test footage [here](https://drive.google.com/file/d/1UDiyydxhWDvyP9tWl6u2ifK5novC7BZl/view?usp=sharing)

## API documentation
I have included the Insomnia collection file in this repository