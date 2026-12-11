# [Persona] — T-PC2-08 Serie de 50 cobros QR reales (opcional)

**Lo hace el Dueño.** Ningún agente simula este paso ni toca credenciales reales. Es **opcional**: la tarea está cerrada salvo esta prueba, y PC-2 no se marca como terminada hasta que vos lo decidas.

## Qué necesitás
- Una cuenta real de Mercado Pago con **sucursal y caja** dadas de alta (la guía es la de T-PC2-01, y la carga de T-PC2-02 en **Configuración → Cuentas de cobro**).
- El **QR impreso** de esa caja, pegado en el mostrador.
- El **Access Token de producción** a mano (de tus integraciones de Mercado Pago). Lo pegás en la pantalla de la caja, **no** en el chat ni en un archivo.
- Un celular con Mercado Pago (o una cuenta distinta) para pagar 50 veces.
- Tiempo estimado: 40–60 minutos (cada cobro tarda unos 30–60 s entre escanear y confirmar).

## Pasos
1. **Montos de prueba.** Armá una lista de 50 montos distintos entre $1 y $5, cada uno con centavos distintivos (por ejemplo `$1,17`, `$1,23`, `$2,04`…). Así cada cobro se reconoce en el celular y en la base.
2. **Levantar el sistema con Mercado Pago real.** `make dev` fuerza `POS_MP=falso`, así que no sirve para esto. Levantá el backend con el mismo comando que `make dev-backend` en el `Makefile`, **sin** la línea `POS_MP=falso` (los datos quedan en `./.dev-data`, igual que siempre). Después entrá a la caja desde el navegador.
   ```bash
   cd /home/arod/Projects/pos
   sed -n '/^dev-backend:/,/^$/p' Makefile   # copiá el comando y sacá POS_MP=falso
   ```
3. **Cargar el token en la pantalla.** En **Configuración → Cuentas de cobro** conectás la cuenta con el token y tu PIN del Dueño (como en T-PC2-02). Verificá que diga **conectada** y que tenga caja.
4. **Cobrar 50 veces.** Para cada monto de la lista: `Espacio` → `3` → **Cobrar con QR (Enter)**, escribí el monto, pagalo con el celular escaneando el QR impreso y esperá a que la venta se confirme sola. Después seguí con la próxima. No cancelar ni confirmar a mano: si alguna venta no se confirma sola, anotá el número de ticket y el motivo que muestra la caja, y no la repitas.
5. **Verificar en la base.** Cuando termines, corré la consulta de abajo. Reemplazá la fecha de la línea `created_at >=` por la de tu **primer** cobro de la corrida (en UTC, con `Z`; restá 3 horas a la hora argentina).
   ```bash
   sqlite3 -readonly -header /home/arod/Projects/pos/.dev-data/pos.db <<'SQL'
   WITH corrida AS (
     SELECT DISTINCT venta_id FROM intento_cobro
     WHERE medio = 'QR' AND estado = 'Aprobado'
       AND created_at >= '2026-12-15T00:00:00.000Z'
   )
   SELECT
     (SELECT COUNT(*) FROM corrida)                                           AS cobros_qr_aprobados,
     (SELECT COUNT(*) FROM venta WHERE estado = 'Confirmada'
        AND id IN (SELECT venta_id FROM corrida))                             AS ventas_confirmadas,
     (SELECT COUNT(*) FROM (SELECT id_externo FROM pago
        WHERE id_externo IS NOT NULL
        GROUP BY id_externo HAVING COUNT(DISTINCT venta_id) > 1))             AS id_externo_en_mas_de_una_venta,
     (SELECT COUNT(*) FROM (SELECT c.venta_id FROM corrida c
        LEFT JOIN pago p ON p.venta_id = c.venta_id
        GROUP BY c.venta_id HAVING COUNT(p.id) <> 1))                         AS ventas_sin_exactamente_1_pago;
   SQL
   ```
   - Si la corrida fue en la base de producción, la ruta es `/var/lib/pos/pos.db`. La consulta es de solo lectura (`-readonly`): no modifica nada.

## Qué deberías ver
- Si sale bien, la consulta devuelve una sola fila con:
  - `cobros_qr_aprobados` = **50**
  - `ventas_confirmadas` = **50**
  - `id_externo_en_mas_de_una_venta` = **0**
  - `ventas_sin_exactamente_1_pago` = **0**
- Si no: anotá la fila completa y el número de ticket de las ventas que no cuadran. No lo arregles a mano en la base; pasá los datos al orquestador.

## Qué anotar y devolver
- La fila de la consulta (solo los 4 números, sin datos de clientes).
- Cuántos cobros hiciste y si alguno quedó sin confirmar (número de ticket y motivo).
- Hora de inicio y de fin de la corrida.
- ⚠️ No pegues tokens, contraseñas, certificados ni datos personales en el chat ni en el repositorio.

## Dónde se anota el resultado
- En la sección **Resultado** de este archivo (la completa el agente con lo que informes).
- El orquestador lo pasa a `docs/tareas/T-PC2-08/05-verificacion.md` y a la bitácora de `docs/tareas/T-PC2-08/ESTADO.md`.
- Recién con ese resultado (y tu decisión) se tilda T-PC2-08 y se evalúa PC-2 en `docs/PLAN_IMPLEMENTACION.md`.

## Resultado (lo completa el agente con lo que informa el Dueño)
- Fecha: pendiente
- Resultado: pendiente (prueba opcional, sin hacer)
