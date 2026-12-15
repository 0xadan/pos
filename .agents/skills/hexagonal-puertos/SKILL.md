---
name: hexagonal-puertos
description: Arquitectura hexagonal del POS — módulos de backend/internal, dominio sin dependencias de infraestructura, un puerto (interfaz) por sistema externo con adaptador real y adaptador falso, inyección en cmd/server, configuración de adaptadores para make dev y pruebas, y exposición de todo por API para la fase Android. Usala al crear un módulo, un puerto, un adaptador o al decidir dónde va un archivo.
---

# Arquitectura hexagonal

Fuentes: `CLAUDE.md` (Arquitectura), RNF-07, RNF-08, 10.1.

## Módulos
`backend/internal/{shared, pos, catalogo, ofertas, pagos, fiscal, hardware, contabilidad, compras_ia, backups}`. Los mismos nombres en código y documentación.

Estructura sugerida dentro de cada módulo (fijarla en T-PC1-01 con ADR):
```text
internal/catalogo/
├── dominio/        # entidades, reglas, errores, PUERTOS (interfaces). Sin imports de infraestructura.
├── servicio/       # casos de uso: orquestan dominio + puertos + transacciones
├── adaptadores/
│   ├── sqlite/     # repositorios
│   ├── http/       # handlers JSON (o en un paquete api común)
│   └── falso/      # adaptadores falsos para dev y pruebas
```
`scripts/agentes/guardarrailes.py` verifica que `*/dominio/` no importe `net/http`, `database/sql`, `modernc.org/sqlite`, `github.com/coder/websocket` ni `/adaptadores` (configurable en `.agents/config/agentes.json`).

## Puertos y adaptadores

| Puerto | Real | Falso | Etapa |
| :--- | :--- | :--- | :--- |
| `Reloj` | `time.Now().UTC()` | fijo/avanzable | PC-1 |
| `GeneradorUUID` | `crypto/rand` | secuencial | PC-1 |
| `AlmacenSecretos` | AES-GCM + clave de datos en disco | memoria | PC-1 |
| `Impresora` (incluye pulso de cajón) | ESC/POS en `/dev/epson-pos` | escribe bytes a archivo (golden) | PC-1 |
| `CatalogoEAN` | Open Food Facts (con `CACHE_EAN`) | respuestas fijas | PC-1 |
| `LLM` | proveedor elegido | respuestas fijas | PC-1 |
| `Conversador` (asistente, ADR 0058/0059) | Gemini Interactions con function calling | falso por palabras clave o guion | PC-5 |
| `TerminalTarjeta` | Manual (PC-1), MP Point (PC-2), Payway (PC-6) | aprueba/rechaza/timeout programable | PC-1 |
| `MercadoPago` | API de Orders/Payments | servidor falso programable | PC-2 |
| `ARCA` (WSAA/WSFEv1) | homologación / producción | falso con numeración y fallas | PC-3 |
| `Balanza` (etiquetas, PLU) | archivo para iTegra/Qendra | archivo temporal | PC-4 |
| `Drive` | Google Drive `drive.file` | carpeta local | PC-4 |

- El puerto se define en el **dominio que lo usa**, con nombres en español (`Imprimir(ctx, Documento) error`).
- El adaptador falso es de primera clase: lo usan `make dev` y las pruebas; tiene que poder simular fallas (timeout, respuesta perdida, 429, papel agotado).
- Elegir real/falso por configuración (`adaptadores.impresora: "falso" | "escpos"`), nunca por `if testing`.

## Inyección
`backend/cmd/server/main.go` arma todo: configuración → base → adaptadores → servicios → HTTP. Sin variables globales ni `init()` con efectos.

## API primero
Toda función de la PC tiene endpoint (HTTP JSON + WebSocket para eventos) porque la PWA (AND-1+) reutiliza el backend. El frontend no hace nada que la API no permita.

## Lo que no se hace
- Dominio que importa adaptadores.
- Lógica de negocio en handlers HTTP o en el frontend.
- Un "falso" que no simula fallas.
- Llamar a un adaptador externo dentro de una transacción.
