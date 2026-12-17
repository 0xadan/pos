# Comparación contra los dibujos — T-PC4-02 (operador, PIN del Dueño y Usuarios)

Referencia: `../pos-rediseno/almacen/render/<Nombre>.png` y su `.dc.html` (22 artboards). App: capturas de `e2e/operador-diseno.spec.ts` (commit 9475cc59, `CAPTURAS_DIR`), iteración `20261217-093602-iter-1`, 1366×768 y los dos `*1920`. Método: lado a lado, medición de cajas por color y recortes ampliados ×2 (rol disenador). No se miró la barra lateral ni la diferencia general de letra (Inter contra Adwaita, ya anotada en T-PC4-03).

## Ronda 1 — Veredicto: CAMBIOS REQUERIDOS (9 correcciones)

Coincide al píxel: indicador (44 de alto, borde, «Salir» 55×44), `OperadorLista` (640×460, filas 72, fila elegida), modales PIN (440×640, teclas, «Elegir otro», «Aceptar», aviso ámbar), modales de Usuarios (760×520 y 640×460, pie 88, botones 60), `PinDuenoCajero`, `PinDuenoCobroManual`, `UsuariosBaja`.

| Estado | Coincide | Diferencias | Gravedad |
| :--- | :--- | :--- | :--- |
| `CajaOperadorCajero`, `CajaOperadorDueno`, `…1920` | sí (indicador) | Indicador 2–4 px a la derecha (pastilla «ESCANEO» más ancha por la letra). La captura tiene el ticket vacío; el dibujo, 6 artículos. | aceptable · datos de la captura |
| `CajaOperadorDuenoVerificado` (+`1920`) | no | Insignia «✓ Verificado» 28 de alto contra 24 (35 contra 29 en 1920). | corregir |
| `CajaSinPermiso` | no | Salen dos mensajes: la banda del backend («Esto lo puede hacer solo el Dueño.») y el aviso del dibujo. «Cambiar operador» 44 de alto contra 39. | corregir · 44 aceptable (regla táctil) |
| `OperadorPin`, `OperadorPinMalo`, `PinDuenoMalo` | sí | Ícono de borrar relleno (de `TecladoNumerico`, compartido; ya anotado en T-PC4-03). | para el Dueño |
| `OperadorBloqueado` | no | Botón bloqueado 54 contra 60; tecla vacía clara con borde (dibujo gris sin borde). | corregir |
| `PinDuenoBloqueado` | no | El botón dice «Aceptar» (dibujo «Bloqueado hasta 15:05»); 54 contra 60; tecla vacía clara. | corregir |
| `Usuarios` | no | «+ Nuevo cajero» negro de 45 (dibujo verde de 48); filas 77 contra 78; separación 12 contra 16. | corregir |
| `UsuariosVacia` | no | Falta la tarjeta blanca; ícono al costado (dibujo: persona con «+» arriba del texto); primario negro. | corregir |
| `UsuariosError` | no | Dibujo: aviso rojo de una línea con «Reintentar» y «+ Nuevo cajero» deshabilitado; app: tarjeta grande. | corregir |
| `UsuariosAlta`, `UsuariosAltaError`, `UsuariosCambioPin` | no | Campos 52 contra 56; rótulo 12 px del campo contra 6; puntos del PIN chicos. | corregir |
| `ConfigCajero` | no | Descripción bajo el `h2` de Comercio (T-DIS-06); «Guardar · PIN» negro; texto del campo en x=526 contra 524; el menú suma «Backup» (T-PC4-03). | para el Dueño (compartido) · Backup aceptable |

### Correcciones concretas (ronda 1)
1. `IndicadorOperador.svelte`: insignia «✓ Verificado» con `leading-[normal]` (24 de alto).
2. `CajaPC.svelte`/`CajaAvisos.svelte`: con `sin_permiso` mostrar solo el aviso del dibujo.
3. `VentanaPin.svelte`: botón bloqueado de 60.
4. `VentanaPin.svelte`: el 429 del PIN del Dueño también muestra «Bloqueado hasta HH:MM».
5. `TecladoNumerico.svelte`: hueco vacío deshabilitado en `bg-superficie-2` sin borde.
6. `Usuarios.svelte`: alta verde de 48 (`bg-marca`), deshabilitada con error; filas `min-h-[4.875em]` y `gap-[1em]`.
7. `Usuarios.svelte`: error como aviso rojo de una línea (marco de `BackupDrive.svelte`).
8. `Usuarios.svelte` + `EstadoVacio.svelte`: vacío en tarjeta con ícono de persona «+» arriba del texto.
9. `UsuarioAlta.svelte`, `UsuarioCambioPin.svelte`: campos de 56, sin `mt` extra, PIN `text-[1.2941em] tracking-[6px]`.

### Para el Dueño
- Ícono de borrar del teclado del PIN (relleno contra contorno): es de `TecladoNumerico`, compartido.
- `ConfigCajero`: la descripción bajo «Datos del comercio» y el primario negro vienen de T-DIS-06 (compartido), no de esta tarea.
- «Cambiar operador» del aviso queda en 44 (regla táctil) contra 39 del dibujo.

## Ronda 2 — Veredicto: COINCIDE salvo 4 detalles menores (aceptados)
Capturas `capturas-pc4-02-r2/` tras 9b4f0965. Ocho de las 9 correcciones al píxel (4: `PinDuenoBloqueado` con «Bloqueado hasta 15:05» y 60; 5: hueco `#EDE6D8` sin borde; 6: alta verde de 48, filas 78 y separación 12, que era la del dibujo; 2, 7, 8, 9 iguales). Sin regresiones: 10 estados idénticos a la ronda 1.

| Estado | Lo que queda | Gravedad |
| :--- | :--- | :--- |
| `CajaOperadorDuenoVerificado` (+`1920`) | Insignia 25 contra 24 de alto (31 contra 29); «✓» más chico (letra) | menor, aceptado |
| `UsuariosAltaError` | Borde rojo 1 px hacia afuera (58 contra 56) | menor, aceptado |
| `UsuariosAlta`, `UsuariosAltaError`, `UsuariosCambioPin` | Puntos del PIN 4 px a la derecha | menor, aceptado |
| `CajaSinPermiso` | «Cambiar operador» 149 contra 137 de ancho | menor, aceptado |
