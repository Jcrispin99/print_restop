# Local Printer Bridge (Go)

Bridge local de impresión para POS con operación local-first, idempotencia por `print_ref`, caché SQLite y envío TCP raw ESC/POS a impresoras de red.

## Requisitos

- Go 1.22+
- Acceso de red local a impresoras (puerto 9100)

## Configuración

1. Copia variables de entorno:

```bash
cp .env.example .env
```

2. Exporta variables:

```bash
set -a
source .env
set +a
```

## Ejecutar

```bash
go mod tidy
go run ./cmd/bridge
```

Al iniciar:
- crea/aplica migraciones en SQLite (`DB_PATH`)
- intenta sincronizar `product-station-routes` y `printer-devices` con backend
- si backend no está disponible, sigue operativo con caché local existente

## Probar `/health`

```bash
curl -s http://localhost:17890/health | jq
```

## Probar `/local-print`

```bash
curl -s -X POST http://localhost:17890/local-print \
  -H 'Content-Type: application/json' \
  -H 'X-Bridge-Key: supersecret' \
  -d '{
    "print_ref":"ref-001",
    "source":"pos",
    "company_id":1,
    "table":{"id":12,"name":"MESA 12"},
    "order":{
      "local_order_id":"local-abc-123",
      "notes":"sin cebolla",
      "items":[
        {"product_product_id":10,"name":"Lomo Saltado","qty":2,"notes":""}
      ]
    }
  }' | jq
```

## HTTPS local opcional

Configura:

- `BRIDGE_SCHEME=https`
- `TLS_CERT_FILE=/ruta/cert.pem`
- `TLS_KEY_FILE=/ruta/key.pem`

Luego inicia igual con `go run ./cmd/bridge`.

## Configurar `print.local`

En tu máquina agrega una entrada hosts:

`/etc/hosts`

```text
127.0.0.1 print.local
```

Después podrás usar:

- `http://print.local:17890/health`
- `http://print.local:17890/local-print`

## Tests

```bash
go test ./...
```

Cubre mínimo:
- validación de payload
- idempotencia por `print_ref`
- agrupación de items por impresora
