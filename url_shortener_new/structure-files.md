mi-api/
├── .env                         # Variables locales (ignorado por Git)[cite: 3]
├── .env.example                 # Plantilla de variables para el equipo
├── go.mod                       # Dependencias del módulo[cite: 3]
├── Makefile                     # Atajos: make run, make test, make build[cite: 3]
├── migrations/                  # Archivos .sql de tu base de datos[cite: 3]
├── cmd/
│   └── api/
│       └── main.go              # Punto de entrada: carga config, abre BD e inyecta dependencias[cite: 3, 4]
└── internal/                    # Código privado protegido por el compilador[cite: 1, 3]
    ├── config/
    │   └── config.go            # Lee y valida variables de entorno (getEnv / mustGetEnv)
    ├── database/                # Conexión a la base de datos, pool y healthcheck (Ping)
    │   └── database.go
    ├── server/                  # Capa HTTP transversal (enrutador, middlewares, helpers JSON)
    │   ├── server.go
    │   └── middleware.go
    ├── validator/               # Helpers reutilizables de validación
    │   └── validator.go
    ├── product/                 # <-- Módulo de Productos (todo es package product)
    │   ├── product.go           # Struct Product + reglas de negocio y validación
    │   ├── handler.go           # Endpoints HTTP (Create, Get, Update, Delete)
    │   ├── repository.go        # Queries SQL de productos
    │   └── product_test.go      # Tests unitarios y de handlers[cite: 2]
    └── order/                   # <-- Módulo de Órdenes (todo es package order)[cite: 5, 7]
        ├── order.go
        ├── handler.go
        ├── repository.go
        └── order_test.go
