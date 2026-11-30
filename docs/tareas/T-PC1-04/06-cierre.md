# Cierre — T-PC1-04, parte (a): cifrado y arranque

> Estado actual: la tarea T-PC1-04 queda completa con la parte (b), que está al final de este archivo. Lo de abajo es la parte (a), tal como se cerró.

Commit base: `62aa1dc` · Fecha: 2026-11-30 · Esta tarea **no está completa**: falta la parte (b) (Dueño y PIN, RF-26, *Acepta 2* y *Acepta 3*). No se tilda en el plan.

## Qué se hizo
- Clave de datos de 32 bytes en `secretos/clave-datos` (0600), creada en el primer arranque y reutilizada en los siguientes. Se publica con `link(2)` (desvío del plan, ver ADR 0006).
- Cifrado AES-256-GCM con subclaves HKDF y formato `v1:` (`shared/cifrado`). Sin puerto ni adaptador falso (desvío de la skill hexagonal, ADR 0006).
- `DerivarClaveFrase` (Argon2id) lista, sin pedir la frase todavía (T-PC1-25).
- Arranque (`cmd/server/inicio.go`): verifica carpetas y permisos, dueño de `pos.db`, `-wal` y `-shm`; si falta la clave y ya hay Dueño, no arranca y lo dice; si no hay Dueño, genera la clave.
- `ProtegerOrigen` (Host y Origin exactos, 403 JSON) sobre todo el servidor (cierra la deuda del ADR 0003).
- `make dev` crea `.dev-data/secretos` con 0700.
- `db.Abrir` verifica el dueño de los archivos (cierra el pendiente del ADR 0005).
- Dependencia: `golang.org/x/crypto` v0.59.0 (aprobada); sube `golang.org/x/sys` a v0.50.0 como indirecta.
- Documentación: ADR 0006 nuevo, índice de decisiones, notas en ADR 0003 y 0005, CLAUDE.md (Stack) y adaptadores regenerados, CHANGELOG.
- Pruebas: a1 a a35 en verde (168 pruebas de nivel superior, `make test`); `make lint` en verde; `-race -count=3` en verde. Guardarraíles: 0 errores, 1 aviso falso positivo (registra la ruta de la carpeta, no la clave).

## Qué quedó fuera
- Parte (b): paquete `usuarios`, PIN del Dueño (4 a 8 dígitos), `pos-server dueno-pin`, auditoría `PIN_DUENO_CONFIGURADO`, `RequierePIN`, `x/term` v0.48.0, prueba global de logs (*Acepta 3*), RF-26 y el *Acepta 2*.
- Frase del Dueño y backup cifrado (T-PC1-25).
- Medición de Argon2 en la PC real (pendiente 9).
- Bloqueo por PIN fallido (T-PC4-02).

## Entrada de CHANGELOG
```markdown
- T-PC1-04 (primera parte): la clave que protege los datos sensibles (certificados, tokens) se crea sola en el primer arranque, en `secretos/`, solo para tu usuario, y el programa no la vuelve a generar después. Si la clave falta pero la base ya tiene Dueño, el programa no arranca y te pide restaurar un backup con tu frase, así no se pierden datos en silencio. Si la clave o las carpetas tienen permisos abiertos, tampoco arranca. El programa solo responde a pedidos hechos desde esta misma PC (`127.0.0.1`), y rechaza los que llegan por otro nombre o desde una página web. Todavía no se crea el usuario Dueño ni hay PIN (eso llega en la segunda parte de esta tarea, y recién ahí funciona la protección por clave faltante), y ninguna pantalla guarda secretos aún.
```

## Mensaje de commit propuesto
```text
T-PC1-04: cifrado y arranque (parte a)
```

Atribución:
```text
Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>
```

## Pasos [Persona]
- Ninguno obligatorio en (a). Opcional: el criterio manual de `05-verificacion.md` (primer arranque, reinicio y clave con permisos 0644). Con `make dev` en una carpeta de prueba, no con `.dev-data` si ya tiene datos.

## Aprobación
- Dueño aprobó: sí (2026-11-30) · Commit: parte (a)


---

# Cierre — T-PC1-04, parte (b): Dueño y PIN (cierra la tarea)

Commit base de (b): `b5a3a04` (parte a) · Fecha: 2026-11-30 · Con esta parte, **T-PC1-04 queda completa** (RF-26, RN-21, RNF-04; *Acepta* 1 a 3). El tildado en el plan lo hace el orquestador con la aprobación del Dueño.

## Qué se hizo
- Paquete `shared/usuarios`: el Dueño se crea en el primer arranque, sin PIN. El PIN es de 4 a 8 números y se guarda como hash Argon2id (PHC, 19 MiB, t=2, p=1) sobre `HMAC-SHA256(pepper, PIN)`, con pepper derivado de la clave de datos (subclave `pin/pepper/v1`). `RequierePIN` compara en tiempo constante, con un solo cálculo de Argon2 a la vez. Un Dueño inactivo no autoriza.
- Auditoría de RN-21: `PIN_RECHAZADO` (con motivo, sin PIN ni hash) y `PIN_DUENO_CONFIGURADO`, en la misma transacción que el `pin_hash`.
- `pos-server dueno-pin` (en desarrollo, `make dev-pin`): pide el PIN dos veces por terminal, sin eco. Hasta 3 intentos. Ctrl+C no guarda nada. Si ya hay PIN, no lo cambia. Se niega con un pipe.
- Arranque: si el Dueño no tiene PIN, avisa «Falta configurar el PIN del Dueño: corré pos-server dueno-pin». Con PIN, no avisa. Un argumento desconocido da «Uso: pos-server [dueno-pin]» y código 1.
- Prueba global de logs (*Acepta 3*): `TestAcepta3_NingunSecretoEnLogs` (b37), en texto y JSON.
- Dependencia aprobada: `golang.org/x/term` v0.48.0 (lectura sin eco). No cambia otras versiones.
- Documentación: entrada de CHANGELOG («segunda parte»), ADR 0006 completo (con los riesgos aceptados y el Dueño inactivo), `CLAUDE.md` (Stack) y adaptadores regenerados (`make agentes-check` en verde).
- Pruebas: `make test` en verde (208 pruebas de nivel superior, 923 ejecuciones), `-race` en verde, `make lint` en verde. Guardarraíles: 0 errores, 3 avisos falsos positivos (registran la carpeta o el error, no valores). `trazabilidad.py`: 3/3 (RNF-04, RN-21, RF-26).

## Qué quedó fuera
- Ninguna ruta usa `RequierePIN` todavía: el *Acepta 2* se prueba con pruebas automáticas hasta que lleguen las acciones de RN-21.
- Cambiar el PIN desde Configuración: la pantalla no existe. El mensaje «El PIN ya está configurado. Para cambiarlo, usá Configuración.» todavía no lleva a ningún lado.
- Recuperar un PIN olvidado: T-PC1-24/26 (con backup y frase).
- Bloqueo tras 5 PIN fallidos: T-PC4-02.
- Frase del Dueño y backup cifrado: T-PC1-25.
- Medición de Argon2 en la PC real: pendiente 9 del plan.

## Para decidir en este cierre (el Dueño)
1. **Textos de `dueno-pin`** (no fijados por el plan): «PIN del Dueño (4 a 8 números):», «Repetilo:», «Listo: el PIN quedó guardado.», «El PIN ya está configurado. Para cambiarlo, usá Configuración.», «Los dos PIN no coinciden.», «Se canceló: el PIN no quedó guardado.», «Demasiados intentos: el PIN no quedó guardado.», «Corré dueno-pin desde una terminal: el PIN no se puede pasar por un pipe.», «No se pudo guardar el PIN.». ¿Están bien así?
2. **Código 1 ante argumentos desconocidos**: `pos-server dueno_pin` no levanta el servidor y avisa el uso. ¿Lo aprobás?
3. **Dueño inactivo sin PIN** (solo editando la base a mano): hoy `dueno-pin` pide el PIN y falla al guardar sin escribir nada. ¿Se acepta así o se agrega un chequeo previo?

## Riesgos aceptados (detalle en ADR 0006)
- PIN corto (4 a 8 dígitos) sin bloqueo hasta PC-4. Mitigan: solo escucha en `127.0.0.1`, Host/Origin, un Argon2 a la vez y auditoría de cada rechazo.
- Semáforo de Argon2 sin mirar el contexto: se acepta hasta que haya API (AND-1).
- `OperadorID` inexistente: se rechaza sin fila de auditoría.
- Ctrl+C durante la lectura: la goroutine queda colgada hasta que termina el proceso.
- Memoria de Argon2 frente a RNF-02: sin medir en la PC real (pendiente 9).

## Entrada de CHANGELOG
Ver `CHANGELOG.md`, entrada «T-PC1-04 (segunda parte)» en «Agregado», encima de la de la parte (a).

## Mensaje de commit propuesto
```text
T-PC1-04: Dueño y PIN (parte b)

Crea el usuario Dueño en el primer arranque y el comando dueno-pin
para cargar el PIN por terminal, sin eco. El PIN se guarda como hash
Argon2id con pepper derivado de la clave de datos. Un PIN incorrecto
se rechaza y queda en la auditoría. Agrega golang.org/x/term v0.48.0.
Cierra RF-26 y RN-21 de T-PC1-04 (Acepta 2 y 3).

Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>
```

## Pasos [Persona]
Fuera de `make test`. El paso 6 lo recomendamos especialmente: Ctrl+C y la lectura sin eco en una terminal real no los cubren las pruebas automáticas (P6). Conviene probar en una carpeta de prueba o en `.dev-data` solo si no tiene datos que quieras conservar (si los tiene, copiala antes):
1. `make dev`: debería arrancar y avisar «Falta configurar el PIN del Dueño…». Cortar con Ctrl+C.
2. `make dev-pin`: escribir un PIN de prueba dos veces. No se ve, y termina con «Listo: el PIN quedó guardado.».
3. `make dev-pin` otra vez: «El PIN ya está configurado…». Después `make` muestra «Error 1», que es esperado.
4. `make dev`: arranca sin pedir nada y sin el aviso.
5. `mv .dev-data/secretos/clave-datos .dev-data/clave-prueba && make dev`: no arranca («Falta la clave de datos…»). Devolver con `mv .dev-data/clave-prueba .dev-data/secretos/clave-datos`.
6. `make dev-pin DEV_DATA=$(mktemp -d)` y Ctrl+C a mitad del PIN: no guarda nada, y lo que escribas después en la terminal se tiene que ver normal.

## Aprobación
- Dueño aprobó la parte (b) y los 3 puntos tal como están: sí (2026-11-30) · Commit: parte (b)
