# Local Printer Bridge (Go)

Bridge local de impresión para POS con operación local-first, idempotencia por `print_ref`, caché SQLite y envío TCP raw ESC/POS a impresoras de red.

---

## Requisitos

- [Go 1.22+](https://go.dev/dl/)
- [mkcert](https://github.com/FiloSottile/mkcert) — para HTTPS local con certificado confiable
- Acceso de red local a impresoras (puerto TCP 9100)

---

## 1. Instalar mkcert y generar certificados

> **Instalar una sola vez por máquina.** mkcert registra una CA local en el keychain del sistema para que el browser confíe automáticamente.

### macOS

```bash
brew install mkcert
mkcert -install
```

### Windows

```powershell
# Usando Chocolatey
choco install mkcert

# O usando Scoop
scoop bucket add extras
scoop install mkcert
```

Luego en una terminal con permisos de administrador:

```powershell
mkcert -install
```

> ⚠️ En Windows es **obligatorio** abrir la terminal como Administrador para que `mkcert -install` pueda registrar la CA en el almacén de certificados del sistema.

### Generar el certificado (en la carpeta del proyecto)

```bash
cd /ruta/al/proyecto
mkcert localhost 127.0.0.1 ::1
```

Esto genera dos archivos:

| Archivo | Descripción |
|---|---|
| `localhost+2.pem` | Certificado público |
| `localhost+2-key.pem` | Clave privada |

Los certificados son válidos **~2 años** y solo necesitan regenerarse si expiran o si se mueven a una máquina nueva.

---

## 2. Configuración

Copia el archivo de ejemplo y edítalo:

```bash
cp .env.example .env
```

Valores clave en `.env`:

```env
BRIDGE_SCHEME=https
TLS_CERT_FILE=./localhost+2.pem
TLS_KEY_FILE=./localhost+2-key.pem
BRIDGE_API_KEY=tu-clave-secreta
BACKEND_BASE_URL=https://tudominio.com/api
BACKEND_TOKEN=tu-token-de-api
TENANT_MODE=subdomain
TENANT_KEY=nombre-del-tenant
```

> La app lee `.env` automáticamente al iniciar. No necesitas exportar variables manualmente.

---

## 3. Ejecutar en desarrollo

```bash
go mod tidy
go run ./cmd/bridge
```

Al iniciar:
- Aplica migraciones SQLite (`DB_PATH`)
- Sincroniza rutas y dispositivos con el backend
- Si el backend no está disponible, continúa con caché local

Verificar que está corriendo:

```bash
curl -sk https://localhost:17890/health | jq
```

---

## 4. Build para producción

### macOS / Linux

```bash
go build -o bridge ./cmd/bridge
./bridge
```

### Windows (cross-compile desde mac/linux)

```bash
GOOS=windows GOARCH=amd64 go build -o bridge.exe ./cmd/bridge
```

O directamente en Windows (PowerShell):

```powershell
go build -o bridge.exe ./cmd/bridge
.\bridge.exe
```

> El binario resultante es autocontenido — no necesita Go instalado en la máquina destino.

---

## 5. Despliegue en Windows como servicio (background)

Para que el bridge corra automáticamente al encender la máquina sin ventanas visibles, se recomienda usar **NSSM** (Non-Sucking Service Manager).

### Instalar NSSM

```powershell
choco install nssm
```

O descargarlo manualmente desde [nssm.cc](https://nssm.cc/download).

### Registrar el bridge como servicio

Abre PowerShell como **Administrador**:

```powershell
nssm install LocalPrinterBridge "C:\ruta\al\bridge.exe"
nssm set LocalPrinterBridge AppDirectory "C:\ruta\al\proyecto"
nssm set LocalPrinterBridge AppStdout "C:\ruta\al\proyecto\logs\bridge.log"
nssm set LocalPrinterBridge AppStderr "C:\ruta\al\proyecto\logs\bridge.log"
nssm set LocalPrinterBridge Start SERVICE_AUTO_START
nssm start LocalPrinterBridge
```

> Crea la carpeta `logs\` antes de correr estos comandos.

### Comandos útiles del servicio

```powershell
nssm status LocalPrinterBridge   # ver estado
nssm stop LocalPrinterBridge     # detener
nssm restart LocalPrinterBridge  # reiniciar
nssm remove LocalPrinterBridge   # desinstalar servicio
```

### Alternativa sin NSSM — Tarea programada de Windows

Si no quieres instalar NSSM, puedes usar el Programador de tareas:

```powershell
schtasks /create `
  /tn "LocalPrinterBridge" `
  /tr "C:\ruta\al\bridge.exe" `
  /sc onstart `
  /ru SYSTEM `
  /f
```

---

## 6. Despliegue en macOS como servicio (background)

Crea el archivo `/Library/LaunchDaemons/com.ikoodev.bridge.plist`:

```xml
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN"
  "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key>
  <string>com.ikoodev.bridge</string>
  <key>ProgramArguments</key>
  <array>
    <string>/ruta/al/bridge</string>
  </array>
  <key>WorkingDirectory</key>
  <string>/ruta/al/proyecto</string>
  <key>RunAtLoad</key>
  <true/>
  <key>KeepAlive</key>
  <true/>
  <key>StandardOutPath</key>
  <string>/var/log/bridge.log</string>
  <key>StandardErrorPath</key>
  <string>/var/log/bridge.log</string>
</dict>
</plist>
```

Carga el servicio:

```bash
sudo launchctl load /Library/LaunchDaemons/com.ikoodev.bridge.plist
sudo launchctl start com.ikoodev.bridge
```

---

## 7. Probar el endpoint

```bash
curl -sk -X POST https://localhost:17890/local-print \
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

---

## Notas de seguridad

- El archivo `localhost+2-key.pem` es la **clave privada** — no subirla al repositorio (está en `.gitignore`)
- Cambia `BRIDGE_API_KEY` en producción, nunca uses `supersecret`
- Los certificados de mkcert son válidos **solo en la máquina donde se instaló la CA** (`mkcert -install`)
