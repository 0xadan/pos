# 0107: el PIN no se repite entre usuarios activos

**Estado:** aceptada (2026-12-23), backend (T-NUE-95).

## Decisión
- Al dar de alta un Cajero y al cambiar un PIN (de Cajero o del Dueño), el PIN nuevo se verifica con Argon2id contra el hash de cada otro usuario activo (los hashes no se comparan entre sí). Si coincide: 409 `pin_repetido`.
- El error revela que un PIN existe. Solo se llega con el PIN del Dueño ya autorizado; como un Dueño que quedó verificado en una caja sin mirar podría usarlo para adivinar PINes, desde la quinta coincidencia en una hora no se puede poner ningún PIN (429 `pin_bloqueado`). Cada coincidencia queda como `PIN_RECHAZADO` con motivo `pin_repetido`.
- El contador vive en memoria: reiniciar lo borra (requiere acceso a la PC).

## Consecuencias
- Un PIN de Cajero ya no puede ser igual al del Dueño, que es lo que autoriza las acciones sensibles.
- Los repetidos que ya existan siguen andando; reactivar un Cajero no vuelve a controlar.
- Cada alta o cambio tarda un Argon2 más por usuario activo.
