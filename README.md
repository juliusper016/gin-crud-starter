# gin-crud-starter
created the starter with a Product CRUD API, Gin, PostgreSQL via GORM, Redis caching, Docker Compose, and .env configuration. It uses the flow handler → service → repository → PostgreSQL. Redis caches individual product reads; updates and deletes clear the matching cache entry.
