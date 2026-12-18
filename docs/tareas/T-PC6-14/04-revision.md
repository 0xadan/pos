# Revisión — T-PC6-14

Diff revisado: `605c659..HEAD` de `tarea/T-PC6-14`
Revisores: alcance, seguridad, datos, pruebas · Rondas: 2

| # | Sev. | Dónde | Hallazgo | Regla | Revisor | Resolución |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| 1 | IMPORTANTE | `servicio/frase.go` | El backup usaba el contexto del pedido: si se cortaba, el día quedaba `FALLIDO` | RN-07 | datos | corregido (`WithoutCancel` en todo el backup) y con prueba |
| 2 | IMPORTANTE | `servicio/frase.go` | Cambiar la frase entre leer la clave y copiar la base dejaba adentro una clave distinta de la que abre el paquete | RNF-11 | datos | corregido (candado entre cambiar y crear) y con prueba |
| 3 | IMPORTANTE | `servicio/frase_test.go` | La falla de la base no tenía prueba en el Z ni en `EstadoFrase` | RN-07 | pruebas, datos | prueba agregada |
| 4 | MENOR | `sqlite/frase.go` | Fecha leída sin `db.LeerFecha` | convención | datos | corregido |
| 5 | MENOR | `BackupCierreZ` | Sin frase cargada, quien cierra (también el Cajero) elige la frase de ese backup | RNF-04 | seguridad | ya era así y el plan lo mantiene hasta cambiar la pantalla; anotado en `FRONTEND-PENDIENTE.md` para retirarlo |
| 6 | MENOR | `cifrado/clave_frase.go` | Copias intermedias de la clave en memoria hasta el GC | RNF-04 | seguridad | aceptado: la clave de datos ya vive en la memoria del proceso |
| 7 | MENOR | registro | Desvíos sin anotar y formato de `FRONTEND-PENDIENTE.md` | — | alcance | corregido |

Mutaciones (revisor-pruebas): 9 probadas, 0 vivas.

## Pantalla (2026-12-17, carril c2)
Revisores: alcance, caja, seguridad, disenador
Ronda 1: 0 bloqueantes; importantes: pie del Z a la izquierda, fecha de la frase en renglón aparte, frase legible detrás del PIN, pendiente de seguridad sin anotar (FRONTEND-PENDIENTE) — todos corregidos; menores aplicados (campos 56 px, borde de error 2 px, rol DUENO para pedir la frase, comentario). Sin abiertos.
