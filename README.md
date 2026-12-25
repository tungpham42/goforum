# Forum (Laravel Go beta, Tailwind, MySQL)

Needs Go 1.27+, Node 22.18+, MySQL and the Laravel CLI.

    cp .env.example .env        # set DATABASE_URL to your MySQL login
    go mod tidy                 # adds the MySQL driver
    npm install
    go run . key:generate
    go run . migrate             # creates tables and three categories
    laravel dev                 # http://localhost:8000

If `go mod tidy` can't resolve go.laravel.com, follow the workspace setup in the
Laravel Go installation docs (clone the framework beside this folder).
