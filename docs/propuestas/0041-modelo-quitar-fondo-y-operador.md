# Propuesta 0041 — Uso de «Quitar fondo» y operador del dispositivo (7.2)

- Estado: propuesta (delegable; decisión del Dueño delegado en T-PC6-13)
- Detectada en: T-PC6-13 (migración `0047_pendientes_menores`, provisoria; y migración `0035_operador_dispositivo`, de T-PC4-02)
- Sección del documento maestro: 7.2 (entidad `DISPOSITIVO` y nueva `FOTO_QUITAR_FONDO_USO`); RF-26, RF-56

## Motivo
Dos piezas del código no tienen reflejo en 7.2:

1. **`foto_quitar_fondo_uso`**: registro de solo agregado de cada pedido de «Quitar fondo» que llega al LLM. Sostiene el tope diario `foto_quitar_fondo_por_dia` (`config/ia.json`, 30 por defecto, entre 1 y 500; al pasarlo, `429 tope_quitar_fondo`). Sin tabla, el tope no tiene dónde contar y no sobrevive a un reinicio.
2. **`dispositivo.operador_usuario_id`**: operador activo de cada dispositivo (T-PC4-02, migración 0035; índice parcial en la 0047). El maestro no lo registra en `DISPOSITIVO`.

## Texto actual
> `DISPOSITIVO { int id PK · string nombre · string tipo "CAJA | VISOR | PWA" · string token_hash · datetime ultimo_uso · boolean activo }`

No existe `FOTO_QUITAR_FONDO_USO`.

## Texto propuesto
> `DISPOSITIVO { int id PK · string nombre · string tipo "CAJA | VISOR | PWA" · string token_hash · datetime ultimo_uso · boolean activo · int operador_usuario_id FK "USUARIO; NULL = sin operador; cambia con el cambio de operador" }`
>
> `FOTO_QUITAR_FONDO_USO { int id PK · int producto_id FK · int usuario_id FK · int dispositivo_id FK "NULL si no hay dispositivo" · datetime created_at "UTC" }`
>
> Solo agregado: no se edita ni se borra. Cuenta un pedido que llegó al LLM, también si el LLM falla. No cuentan los rechazos previos (sin foto, ya sin fondo, otro quitado en curso). El día del tope sale de la zona horaria de Buenos Aires.
>
> Relaciones: `PRODUCTO ||--o{ FOTO_QUITAR_FONDO_USO : recibe` y `USUARIO ||--o{ FOTO_QUITAR_FONDO_USO : pide`.

## Impacto
- Requisitos / CP: RF-56 (quitar fondo y tope), RF-26 (el Cajero no puede pedirlo: `403 sin_permiso`), RN-21 (el uso no es una acción auditada; no va a `LOG_AUDITORIA`).
- Tareas del plan: T-PC5-04 (quitar fondo), T-PC4-02 (operador), T-PC6-13 (migración 0047 y tope).
- Código ya hecho: sí. Migraciones `0035` y `0047`; `compras_ia/adaptadores/sqlite/usos_fondo.go`; tope en `compras_ia/servicio/fondo.go`.

## Fuera de esta propuesta (quedan pendientes aparte)
Hallazgos que el maestro tampoco tiene y que esta propuesta **no** cubre, para no mezclar decisiones:
- `cobro_recibido.comision_real_centavos` (ADR 0055). El maestro 7.2 la pone solo en `PAGO`. Propuesta propia.
- `merma_consumo` (T-PC5-07), con `dispositivo_id` y `costo_real`. No está en 7.2. Propuesta propia.
- `lectura_boleta*` (T-PC5-09): la 0038 figura como aplicada, pero el nombre de las tablas no aparece en 7.2 con esa forma. Revisar al proponer lo anterior.

## Alternativas
- **Tope en memoria** (sin tabla): más simple, pero se pierde al reiniciar y no deja rastro para el Dueño. Descartada.
- **Contar desde `LOG_AUDITORIA`**: mezcla un conteo de consumo con la auditoría de acciones de RN-21, que es otra cosa. Descartada.
- **Tabla de solo agregado** (propuesta): elegida; igual que las demás tablas de registro de CLAUDE.md.

## Si se aprueba
- Se incorpora a 7.2 con la versión que corresponda y se actualiza la migración `0047` de provisoria a definitiva.
- **Choque de numeración (T-PC6-13):** `main` ya tiene `0047_pedidos_proveedor.sql` y `0048_entorno_arca.sql`, y la rama tiene 57 commits de atraso. Al rebasar, la migración de esta tarea toma el siguiente número libre (se reserva con `scripts/agentes/reservar.py`) y esta propuesta cambia la referencia.
- No cambia el comportamiento de ningún requisito.
