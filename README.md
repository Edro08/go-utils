## 💻 go-utils

**Descripción:** Una librería de utilidades generales para proyectos en Go. Incluye herramientas reutilizables para configuraciones, logs, CORS, tokens JWT, cifrado y clientes HTTP (REST y SOAP).

### 🔌 Instalación

```bash
go get github.com/edro08/go-utils
```

### 🧊 Configuración

- Importar el paquete

```go
import (
    "github.com/edro08/go-utils/config"
)
```

- Crear una nueva configuración con `config.New`

```go
cfg := config.New(config.Options{
	ExpandEnv:    true,  // Opcional: expande ${VAR} y ${VAR:-default} en YAML
	AutomaticEnv: true,  // Opcional: permite sobrescribir claves vía variables de entorno
	EnvPrefix:    "APP", // Opcional: ej. server.port -> APP_SERVER_PORT
})

// Cargar desde archivo YAML o bytes
_ = cfg.LoadFile("app.yaml")

// Cargar desde struct
_ = cfg.LoadStruct(&myConfig{})
```

- ***Opcional:*** Acceder a valores de configuración, defaults y `Unmarshal`

```go
valor   := cfg.GetString("database.host")
puerto  := cfg.GetIntOr("server.port", 8080)
timeout := cfg.GetDurationOr("server.readTimeout", 15*time.Second)
tlsOn   := cfg.GetBoolOr("server.tls", true)

// Decodificar una sección directamente en un struct tipado
var srvCfg ServerConfig
_ = cfg.Unmarshal("server", &srvCfg)
```

- Establecer o actualizar valores

```go
_ = cfg.Set("app.version", "2.0")
```

### 🧊 Logs

- Importar el paquete

```go
import (
    "github.com/edro08/go-utils/logger"
)
```

- Crear un nuevo logger con `logger.New` (`Options{}` usa `INFO`, `FormatJSON`, `Stdout` y `AddSource: false` por defecto)

```go
opts := logger.Options{
	MinLevel:  logger.INFO,       // DEBUG, INFO, WARN, ERROR, FATAL (o logger.ParseLevel("INFO"))
	Format:    logger.FormatJSON, // FormatJSON o FormatText
	Output:    logger.Both,       // Stdout, File o Both
	FilePath:  "./logs/app.log",  // Ruta de archivo .log o carpeta para timestamp automático
	AddSource: false,             // Opcional: si es true, registra paquete/archivo.go recortado
}

log, err := logger.New(opts)
if err != nil {
	panic(err)
}
defer func() { _ = log.Close() }()
```

- ***Opcional:*** Agregar registros, contexto (`*Ctx`) y grupos
```go
log.Info("Titulo", "key", "value")
log.Debug("Mensaje debug", "modulo", "auth")
log.Error("Error capturado", "err", err)
log.InfoCtx(ctx, "Operación con contexto", "id", 42)

// Logger contextual con atributos fijos o grupos (retorna logger.ILogger)
authLogger := log.With("modulo", "auth").WithGroup("http")
authLogger.Info("Petición procesada", "status", 200)

// Acceder directamente a la instancia *slog.Logger nativa
stdSlog := log.Slog()
```

### 🧊 CORS

- Importar el paquete

```go
import (
    "github.com/edro08/go-utils/cors"
)
```

- Crear un handler CORS con `cors.NewCors`

```go
opts := cors.Options{
	AllowedOrigins:   []string{"https://example.com"},
	AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
	AllowedHeaders:   []string{"Content-Type", "Authorization"},
	ExposedHeaders:   []string{"X-Total-Count"},
	AllowCredentials: true,
	MaxAge:           3600,
}

handler, err := cors.NewCors(opts)
if err != nil {
	panic(err)
}
```

- ***Opcional:*** Envolver tu mux o handler principal

```go
http.ListenAndServe(":8080", handler.Middleware(mux))
```

### 🧊 JWT

- Importar el paquete (soporta `HS256`/`HS384`/`HS512`, `RS256`/`RS384`/`RS512`, `PS256`/`PS384`/`PS512`, `ES256`/`ES384`/`ES512` y `EdDSA`)

```go
import (
    "github.com/edro08/go-utils/jwt"
)
```

- Firmar un token con `jwt.Sign`

```go
key, _ := jwt.ParseRSAPrivateKeyFromPEMFile("private.pem") // o jwt.ParseRSAPrivateKeyFromPEM(bytes)

signed, err := jwt.Sign(jwt.SignOptions{
	ID:            "token-123",
	Algorithm:     jwt.RS256,
	Key:           key,
	Issuer:        "api",
	Subject:       "user-123",
	Audience:      []string{"web-app"},
	Expiration:    1 * time.Hour,
	CustomHeaders: map[string]string{"kid": "key-2026-01"},
	CustomClaims:  map[string]any{"role": "admin"},
})
```

- Verificar un token y obtener sus claims con `jwt.Verify`

```go
claims, err := jwt.Verify(jwt.VerifyOptions{
	Token:     signed,
	Algorithm: jwt.RS256,
	Key:       &key.PublicKey,
	Issuer:    "api",           // Opcional
	Subject:   "user-123",      // Opcional
	Audience:  "web-app",       // Opcional
	Leeway:    5 * time.Second, // Opcional
})
```

- Inspeccionar claims y headers sin verificar firma (ej. para leer `kid` antes de llamar a `Verify`)

```go
rawClaims, headers, err := jwt.ParseUnverified(signed)
```

### 🧊 Cifrado RSA

- Importar el paquete

```go
import (
    "github.com/edro08/go-utils/crypto/rsa"
)
```

- Cifrar y descifrar con RSA-OAEP SHA-256 (soporta llaves privadas PKCS#1/PKCS#8 y públicas PKIX/PKCS#1)

```go
privKey, _ := rsa.ParsePrivateKeyFromPEMFile("private.pem") // o rsa.ParsePrivateKeyFromPEM(bytes)
pubKey, _  := rsa.ParsePublicKeyFromPEMFile("public.pem")   // o rsa.ParsePublicKeyFromPEM(bytes)

ciphertext, _ := rsa.Encrypt(pubKey, []byte("mensaje secreto"))
plaintext, _  := rsa.Decrypt(privKey, ciphertext)
```

### 🧊 Cifrado AES-GCM

- Importar el paquete

```go
import (
    "github.com/edro08/go-utils/crypto/aesgcm"
)
```

- Cifrar y descifrar con AES-GCM

```go
key := []byte("32-byte-key-here-1234567890abcde")

ciphertext, _ := aesgcm.Encrypt(key, []byte("mensaje secreto"))
plaintext, _  := aesgcm.Decrypt(key, ciphertext)
```

### 🧊 Cifrado AES-CBC

- Importar el paquete

```go
import (
    "github.com/edro08/go-utils/crypto/aescbc"
)
```

- Cifrar y descifrar con AES-CBC

```go
key := []byte("32-byte-key-here-1234567890abcde")
iv  := []byte("16-byte-iv-here!")

ciphertext, _ := aescbc.Encrypt(key, iv, []byte("mensaje secreto"))
plaintext, _  := aescbc.Decrypt(key, iv, ciphertext)
```

### 🧊 Cifrado Poscuántico Híbrido HPKE (Recomendado)

- Importar el paquete (estándar **RFC 9180**: `MLKEM768-X25519` + `HKDF-SHA256` + `AES-256-GCM`)

```go
import (
    "github.com/edro08/go-utils/crypto/hpke"
)
```

- Generar llaves, serializar en PEM y cifrar/descifrar con protección híbrida clásica (X25519) + poscuántica (ML-KEM-768)

```go
privKey, _ := hpke.GenerateKey()
pubKey := privKey.PublicKey()

// Opcional: guardar/cargar llaves en PEM
privPEM, _ := hpke.EncodePrivateKeyToPEM(privKey)
pubPEM, _  := hpke.EncodePublicKeyToPEM(pubKey)
_, _ = hpke.ParsePrivateKeyFromPEM(privPEM)
_, _ = hpke.ParsePublicKeyFromPEM(pubPEM)

ciphertext, _ := hpke.Encrypt(pubKey, []byte("mensaje secreto híbrido")) // info opcional como 3er arg
plaintext, _  := hpke.Decrypt(privKey, ciphertext)
```

- **Interoperabilidad:** sigue el estándar **HPKE RFC 9180** (modo Base, sin AAD, `enc || ciphertext`) con `MLKEM768-X25519` + `HKDF-SHA256` + `AES-256-GCM`.

### 🧊 Encapsulamiento de Claves ML-KEM (FIPS 203)

- Importar el paquete (**ML-KEM-768 / ML-KEM-1024** puro para negociar una llave compartida de 32 bytes)

```go
import (
    "github.com/edro08/go-utils/crypto/aesgcm"
    "github.com/edro08/go-utils/crypto/mlkem"
)
```

- Encapsular y desencapsular la llave compartida (combinable manualmente con `aesgcm` u otro cifrado simétrico)

```go
privKey, _ := mlkem.GenerateKey768() // o mlkem.GenerateKey1024()
pubKey := privKey.EncapsulationKey()

// Emisor: encapsula una llave compartida de 32 bytes y cifra el mensaje con AES-256-GCM
sharedKey, kemCT, _ := mlkem.Encapsulate768(pubKey)
msgCT, _ := aesgcm.Encrypt(sharedKey, []byte("mensaje secreto poscuántico"))

// Receptor: recupera la misma llave compartida y descifra
recoveredKey, _ := mlkem.Decapsulate768(privKey, kemCT)
plaintext, _ := aesgcm.Decrypt(recoveredKey, msgCT)
```

### 🧊 Hash y Derivación de Claves Argon2id

- Importar el paquete (recomendado para contraseñas y derivación de claves simétricas)

```go
import (
    "github.com/edro08/go-utils/crypto/argon2"
)
```

- Hashear y verificar contraseñas en formato PHC (usa parámetros recomendados OWASP por defecto)

```go
encodedHash, _ := argon2.Hash("mi-password-seguro") // o argon2.Hash(pass, customParams)
ok, _ := argon2.Verify("mi-password-seguro", encodedHash)

// Opcional: derivar una llave simétrica de 32 bytes (ej. para aesgcm.Encrypt)
key, _ := argon2.DeriveKey([]byte("mi-passphrase"), salt)
```

### 🧊 Cliente REST

- Importar el paquete

```go
import (
    "github.com/edro08/go-utils/client/rest"
)
```

- Crear el cliente con timeouts, transport, middlewares y logger opcional

```go
c := rest.New(rest.Options{
	Timeout:     10 * time.Second,
	Logger:      log, // Opcional: logger.ILogger
	Middlewares: []rest.Middleware{traceMiddleware},
})

var out UserResponse
var apiErr ErrorResponse

resp, err := c.R(ctx).
	SetURL("https://api.example.com/v1/users").
	SetBearerToken(token).
	SetHeader("X-Request-ID", reqID).
	SetQueryParam("active", "true").
	SetBody(createUserReq). // También soporta SetFormData y SetMultipartFormData / SetFile
	SetResult(&out).
	SetError(&apiErr).
	Post()
```

### 🧊 Cliente SOAP

- Importar el paquete

```go
import (
    "github.com/edro08/go-utils/client/soap"
)
```

- Crear el cliente SOAP (1.1 o 1.2) y enviar peticiones con sobre y manejo de `<Fault>` automático

```go
c := soap.New(soap.Options{
	Version:     soap.Version11, // soap.Version11 o soap.Version12
	Timeout:     15 * time.Second,
	Logger:      log, // Opcional: logger.ILogger
	Middlewares: []soap.Middleware{traceMiddleware},
})

var out GetBalanceResponse
resp, err := c.R(ctx).
	SetURL("https://legacy.example.com/Service.asmx").
	SetAction("http://tempuri.org/GetBalance").
	SetSOAPHeaders(authHeader, traceHeader). // o SetSOAPHeader(authHeader)
	SetBody(GetBalanceRequest{AccountID: "123"}).
	SetResult(&out).
	Send()
```
