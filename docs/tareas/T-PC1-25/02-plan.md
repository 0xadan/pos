# Plan — T-PC1-25

## Objetivo
Implementar backup local cifrado al confirmar Cierre Z y restauración técnica offline.

## Archivos
- `backend/internal/backups/dominio/`: paquete, manifiesto, errores y puertos.
- `backend/internal/backups/servicio/`: creación, cifrado, restauración y aviso mensual.
- `backend/internal/backups/adaptadores/local/`: `VACUUM INTO`, sistema de archivos y permisos.
- `backend/internal/backups/adaptadores/falso/`: fallos simulados de snapshot, cifrado y disco.
- `backend/internal/contabilidad/servicio/cierres.go`: publicar backup desde outbox después del commit.
- `backend/cmd/server/`: conectar servicio, rutas locales mínimas y subcomando de restauración.
- `backend/internal/shared/cifrado/`: reutilizar AES-GCM y derivación Argon2id existentes.
- Pruebas Go nuevas bajo `backend/internal/backups/` y pruebas de enganche en contabilidad.

No se propone frontend nuevo para esta fase: el aviso mensual puede exponerse por API/WebSocket.

## Contrato técnico
- Archivo único versionado `POS-BKP/1`, con cabecera de versión, sal y parámetros.
- Payload como tar autenticado con `pos.db`, config y plantillas permitidas.
- Clave aleatoria de paquete; frase derivada con Argon2id envuelve esa clave y la clave de datos.
- AES-256-GCM con nonce nuevo y AAD por propósito.
- El paquete incluye SHA-256 y rutas permitidas; la frase incorrecta rechaza antes de extraer.
- `VACUUM INTO` usa archivo temporal, integridad y `fsync` antes de renombrar.
- Restauración solo instala después de validar manifiesto, SHA-256 y SQLite.
- Sin migración SQL nueva.

## Enganche al Cierre Z
- Crear la copia de forma síncrona inmediatamente después del commit del Z.
- No revertir ni bloquear el Z si el backup falla; registrar y avisar el fallo.
- Dedupe local por nombre único de turno y último paquete válido.
- El aviso mensual no bloquea operación.
- El modal de Cierre Z pide la frase del Dueño y la envía solo al completar el cierre.
- La copia cifrada se crea después del commit del Z; nunca dentro de la transacción.

## Rutas
- `POS_DIR_BACKUPS`, derivado de `POS_DIR_DATOS/backups`.
- `POS_DIR_DATOS`, `POS_DIR_CONFIG`, `POS_DIR_SECRETOS` existentes/configurables.
- Prohibir rutas fuera del raíz, symlinks y archivos excesivos.
- Pruebas siempre en `t.TempDir()`.

## Tandas y pruebas
1. Dominio y cifrado:
   - RF-25/RN-07/RNF-04: paquete sin secretos en claro y frase incorrecta rechazada.
   - AES-GCM: payload/cabecera alterados fallan.
   - Argon2id: sal, parámetros y límites.
2. Snapshot y outbox:
   - RF-25/RN-07: `VACUUM INTO` consistente y Z no revertido ante falla.
   - Reintento tras reinicio sin duplicar ni sobrescribir el último válido.
3. Restauración:
   - CP-44: restaurar en carpeta temporal conserva ventas y clave.
   - Sin frase/frase incorrecta/package alterado: no hay extracción ni reemplazo parcial.
   - RNF-11: prueba técnica representativa completa en menos de 15 minutos.
4. Rutas, permisos y aviso:
   - RNF-04: permisos privados y rechazo de traversal/symlinks.
   - RF-25: reloj falso, aviso a 30 días, sin bloqueo.

## Comandos
- `cd backend && go test ./internal/backups ./internal/contabilidad/servicio ./internal/shared/cifrado -count=1`
- `make test`
- `make lint`
- `python3 scripts/agentes/guardarrailes.py --base cea14482b1a544ddf3e86334641c9a747a8457df`
- `python3 scripts/agentes/trazabilidad.py --tarea T-PC1-25`

## Criterio manual diferido
- Restaurar en otra PC queda para la validación física final.
- La implementación se verifica técnicamente con temporales y SQLite.

## Decisiones y revisores
- ADR para formato v1 y envoltura criptográfica.
- Sin propuesta al documento maestro: requisitos ya definidos.
- Revisores: alcance, datos, seguridad, caja y verificador.
