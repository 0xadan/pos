# Cierre — T-PC1-04, parte (a): cifrado y arranque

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

