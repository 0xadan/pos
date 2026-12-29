# 0142 — Entrada remota por Tailscale y app instalable en el celular

- Estado: aceptada (2026-12-29, Dueño)
- Tarea: T-AND1-01
- Requisitos: RNF-04, RF-23, RN-21; propuesta 0171
- Cambia: ADR 0010 (un solo listener, cookie, CSP, `Origin`) y ADR 0070 (renglones del diagnóstico)

## Contexto

El celular tiene que entrar a la PC del local, y la PC no puede quedar abierta a internet (RNF-04). Hace falta
decidir cómo llega el pedido al backend, sin que una página o un programa de la PC se cuele por ahí.

## Opciones

| Opción | A favor | En contra |
| :--- | :--- | :--- |
| **A. Segundo listener en `127.0.0.1:7071` detrás de `tailscale serve`, con su propio mux** | La caja no cambia; el celular entra con menos permisos; `serve` pone el certificado HTTPS | Un proceso más que cuidar; depende de que `serve` esté bien configurado |
| B. Un solo puerto y mirar los encabezados `Tailscale-User-*` | Un solo listener | Cualquier programa local puede falsificar esos encabezados |
| C. `tailscale cert` y TLS propio | Sin `serve` | Renovar el certificado a nuestro cargo |
| D. `tsnet` (Tailscale embebido) | Sin proceso aparte | Cientos de dependencias nuevas |
| E. Tailscale Funnel | — | Publica la PC en internet: se rechaza |

## Decisión

1. **Dos entradas, un solo binario.** La entrada de celulares escucha en `POS_DIRECCION_REMOTA` (por defecto
   `127.0.0.1:7071`) y solo se abre si `POS_ORIGEN_REMOTO` tiene un valor que sirve. Sin el valor no se abre nada. Si
   el valor es malo, el puerto está ocupado o el listener se cae, queda en el registro y en Configuración ›
   Dispositivos, y la caja sigue. Tailscale reenvía `https://<pc>.<red>.ts.net` a ese puerto.
2. **Cadena de la entrada de celulares:** origen (Host y Origin exactos contra `POS_ORIGEN_REMOTO`) → sesión del
   celular → lista cerrada de rutas (ADR 0143) → mux. No pasa por el aviso al visor: un celular no pisa al visor.
3. **Funnel rechazado en todo:** si el pedido trae `Tailscale-Funnel-Request`, 403, en cualquier ruta. Los
   encabezados `Tailscale-User-*` no autorizan nada.
4. **Cookie `__Host-pos_celular`:** `Secure`, `HttpOnly`, `SameSite=Strict`, `Path=/`, 400 días, renovada en
   `GET /api/celular/sesion`. Con origen `http://127.0.0.1:<puerto>` (solo desarrollo y e2e) va sin prefijo ni `Secure`.
5. **CSP:** la misma de la caja, con `connect-src 'self' wss://<host>`. El manejador de `/ws` compara `Origin` con el
   origen del contexto, no con `http://` + `Host`.
6. **Dos entradas de Vite, mismo build:** `index.html` (la caja) y `celular.html` (el celular). La PC nunca carga el
   código del celular. `GET /` de la entrada de celulares sirve `celular.html`.
7. **`sw.js` lo arma Go:** lee el manifest de Vite, junta solo los archivos que usa `celular.html`, nombra la caché con
   un hash del contenido, se registra solo desde `celular.html` con `isSecureContext`, primero la caché (abre con la
   PC apagada), y nunca toca `/api`, `/ws` ni lo que no es GET.
8. **Lista cerrada de rutas:** `permisos.Celular` enumera lo que se abre (`/`, `/assets/`, `/sw.js`,
   `/celular/{archivo}`, `/api/celular/*` y `/ws`). Lo que no está da 403. Una prueba obliga a clasificar cada
   patrón del mux.
9. **Instalación:** `scripts/mint/configurar-celulares.sh` se corre a mano con sudo, no lo llama `instalar.sh`.
   Escribe las variables en `/etc/systemd/system/pos.service.d/celulares.conf`, que no viaja en la copia a otra PC.

## Consecuencias

- Un celular que pierde internet no llega a la PC: es un límite de Tailscale; va en el runbook.
- Cambios en `CLAUDE.md`: el renglón del `127.0.0.1` (ahora dos puertos locales, uno detrás de Tailscale) y la
  versión del maestro (v3.47). Se regeneran los adaptadores con `python3 scripts/agentes/generar.py`.
- El diagnóstico suma el renglón 14, «Celulares», que nunca da FALLA (ADR 0070, enmienda).
- La cookie de la caja (`pos_sesion`) no cambia; la del celular es otra, con otro nombre y otra tabla de rutas.
- **Riesgo aceptado:** con la caja detenida, otro programa de la PC podría tomar el puerto 7071 y recibir lo que mande un
  celular, también un PIN. Hace falta que ya haya un programa malicioso en la PC. Con la caja prendida no puede: el
  puerto está ocupado, y si lo estaba de antes, Dispositivos muestra el problema.
- Sin comprobar todavía con un celular real: WebSocket por `serve`, instalación de la app con `ts.net`, y el uso sin
  internet. Quedan para el Dueño ([Persona]).
- Tailscale en el plan pago para uso comercial: lo tiene que contratar el Dueño al usarlo en el local (el runbook dice el
  precio y el plan).

## Cómo se revierte

Quitar `POS_ORIGEN_REMOTO` y `POS_DIRECCION_REMOTA` (o `configurar-celulares.sh --quitar`): la entrada no se abre y la
caja queda igual. Para quitar el código, borrar `cmd/server/celulares.go`, `sesion/{entrada,celular_http,dispositivos_http}.go`,
`web/celular.go` y `frontend/src/celular/`, y sacar el segundo `Vite` del `vite.config.ts`.
