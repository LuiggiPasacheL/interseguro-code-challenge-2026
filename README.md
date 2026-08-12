# QR Matrix Analyzer

Una arquitectura basada en microservicios diseñada para autenticación de usuarios, descomposición/factorización de matrices $QR$ y análisis estadístico sobre los resultados obtenidos.

---

## 🏗️ Arquitectura del Sistema

El proyecto está compuesto por tres componentes principales orquestados con **Docker Compose**:

| Servicio | Tecnología | Puerto Interno | Puerto Expuesto | Descripción |
| --- | --- | --- | --- | --- |
| **`go-app`** | Go (Fiber) | `3000` | `3000` | API 1: Gestión de JWT (`/auth/login`) y cálculo de la Factorización $QR$ (`/qr`). |
| **`node-app`** | Node.js (Expressjs) | `3001` | `3001` | API 2: Análisis estadístico de las matrices resultantes $Q$ y $R$ (`/analyze`). |
| **`nginx`** | Nginx / React | `80` | `8080` | Frontend en SPA (React sin transpilación previa servido vía Nginx). |

> ⚠️ **Importante (Seguridad & JWT):**
> Ambas APIs (`go-app` y `node-app`) **deben compartir exactamente la misma clave secreta (`JWT_SECRET`)**. La primera API (`go-app`) emite el token tras autenticarse en `/auth/login`, y la segunda API (`node-app`) valida la firma del mismo token en el endpoint protegido `/analyze`.

---

## 🚀 Requisitos Previos

* [Docker](https://docs.docker.com/get-docker/)
* [Docker Compose](https://docs.docker.com/compose/install/)

---

## ⚡ Inicio Rápido

1. **Clonar el repositorio:**
```bash
git clone https://github.com/LuiggiPasacheL/interseguro-code-challenge-2026
cd interseguro-code-challenge-2026

```


2. **Levantar los servicios:**
```bash
docker-compose up --build -d

```


3. **Acceder a la aplicación:**
Abre tu navegador e ingresa a: `http://localhost:8080`
4. **Credenciales por defecto:**
* **Usuario:** `user`
* **Contraseña:** `user123`



---

## 🔗 Endpoints de la API

### API 1: Go App (`http://localhost:3000`)

* **`POST /auth/login`**
* **Body:** `{ "username": "user", "password": "user123" }`
* **Respuesta:** `{ "token": "JWT_TOKEN..." }`


* **`POST /qr`**
* **Headers:** `Authorization: Bearer <JWT_TOKEN>`
* **Body:** `{ "matrix": [[12, -51, 4], [6, 167, -68], [-4, 24, -41]] }`
* **Respuesta:** `{ "success": true, "result": { "Q": [...], "R": [...] } }`



---

### API 2: Node App (`http://localhost:3001`)

* **`POST /analyze`**
* **Headers:** `Authorization: Bearer <JWT_TOKEN>`
* **Body:** `{ "Q": [...], "R": [...] }`
* **Respuesta:**
```json
{
  "success": true,
  "data": {
    "maxValue": 167.0,
    "minValue": -68.0,
    "average": 12.5,
    "totalSum": 150.0,
    "isDiagonal": { "Q": false, "R": false }
  }
}

```





---

## 🛠️ Variables de Entorno

Puedes personalizar la configuración modificando las variables de entorno el archivo docker-compose.yaml

```env
PORT=3000
JWT_SECRET=${JWT_SECRET:-SECRET}
```

```env
PORT=3001 
NODE_ENV=${NODE_ENV:-development}
JWT_SECRET=${JWT_SECRET:-SECRET}
JWT_EXPIRES_IN=${JWT_EXPIRES_IN:-24h}
```

---

## 🛑 Detener los Servicios

Para apagar la infraestructura ejecutada en segundo plano:

```bash
docker-compose down

```
