---
name: hexagonal-puertos
description: Arquitectura hexagonal del POS — módulos de backend/internal, dominio sin dependencias de infraestructura, un puerto (interfaz) por sistema externo con adaptador real y adaptador falso, inyección en cmd/server, configuración de adaptadores para make dev y pruebas, y exposición de todo por API para la fase Android. Usala al crear un módulo, un puerto, un adaptador o al decidir dónde va un archivo.
---

# Arquitectura hexagonal

Fuentes: `CLAUDE.md` (Arquitectura), RNF-07, RNF-08, 10.1.

## Módulos
`backend/internal/{shared, pos, catalogo, ofertas, pagos, fiscal, hardware, contabilidad, compras_ia, backups}`. Los mismos nombres en código y documentación.

Estructura de cada módulo (ADR 0003 y 0007):
```text
internal/catalogo/
├── dominio/        # entidades, reglas, errores y puertos que usan tipos del dominio. Sin imports de infraestructura.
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
| `Impresora` (incluye pulso de cajón) | ESC/POS en `/dev/epson-pos` | escribe bytes a archivo (golden) | PC-1 |
| `ConsultorEAN` y `DescargadorFotoEAN` | Open Food Facts y Precios Claros; Carrefour y Jumbo, solo fotos (con `CACHE_EAN`) | respuestas fijas | PC-1 |
| `LLM` | Gemini | respuestas fijas | PC-1 |
| `Conversador` (asistente, ADR 0058/0059) | Gemini Interactions con function calling | falso por palabras clave o guion | PC-5 |
| `TerminalTarjeta` | Manual (PC-1), MP Point (PC-2) | aprueba/rechaza/timeout programable | PC-1 |
| `CuentasMP`, `OrdenesMP`, `ReembolsoOrdenes`, `PagosMP` | API de Orders/Payments | servidor falso programable | PC-2 |
| `WSAA` y `WSFE` (ARCA) | homologación / producción | falso con numeración y fallas | PC-3 |
| `DestinoPLU` (PLU de la balanza) | archivo CSV `generico-1` | `destino_plu` falso | PC-4 |
| `AutorizacionDrive`, `FuenteToken`, `ArchivosDrive` | Google Drive `drive.file` | carpeta `<POS_DIR_DATOS>/drive-falso/`, con fallas programables | PC-4 |

- El cifrado (`shared/cifrado`) no es un puerto ni tiene falso: las pruebas usan el real con `cifrado.ClaveAleatoria()` (ADR 0006).

- El puerto se define en el **módulo que lo usa**, nunca en el adaptador: en `dominio` (`OrdenesMP`, `TerminalTarjeta`, `WSAA`, `WSFE`, `LLM`) o en `servicio` (`Impresora`, `ConsultorEAN`, `DestinoPLU`, los `Repositorio`), con nombres en español (`Enviar(ctx, datos []byte) error`).
- El adaptador falso es de primera clase: lo usan `make dev` y las pruebas; tiene que poder simular fallas (timeout, respuesta perdida, 429, papel agotado).
- Elegir real/falso por configuración (variables `POS_IMPRESORA`, `POS_EAN`, `POS_LLM`, `POS_TERMINAL`, `POS_MP`, `POS_ARCA`, `POS_DRIVE`), nunca por `if testing`.

## Inyección
`backend/cmd/server/main.go` arma todo: configuración → base → adaptadores → servicios → HTTP. Sin variables globales ni `init()` con efectos.

## API primero
Toda función de la PC tiene endpoint (HTTP JSON + WebSocket para eventos) porque la PWA (AND-1+) reutiliza el backend. Excepción a propósito: poner un PIN nuevo del Dueño con la frase va solo por terminal, sin ruta en la API (ADR 0121). El frontend no hace nada que la API no permita.

## Lo que no se hace
- Dominio que importa adaptadores.
- Lógica de negocio en handlers HTTP o en el frontend.
- Un "falso" que no simula fallas.
- Llamar a un adaptador externo dentro de una transacción.
