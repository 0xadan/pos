# FIX-20270101-copias — Copias que ya no están en la PC

| Campo | Valor |
| :--- | :--- |
| Fase actual | HECHA |
| Próximo paso | Ninguno; el push lo hace el Dueño |
| Commit base | c0873e60 |

Los dos pendientes de «Copias de seguridad» (D13), delegados por el Dueño.

1. **`en_disco` en `GET /api/backups` (RF-25).** Dice si el archivo sigue en la carpeta de copias. La pantalla marca «Ya no está en la PC» (y «Subida a Google Drive» si llegó) y no ofrece «Recuperar» ni «Reintentar».
2. **`pos-server crear-backup` sigue sin borrar copias viejas.** Sin cambio de código; quedó en el ADR 0087 y en `docs/sistema/modulos/backups.md`. El pendiente decía que el próximo recorte contaba esa copia: no es así, porque no se anota en la base.

Sin cambios en qué copias se borran, sin migración y sin tocar el documento maestro. Las pruebas se escribieron antes del arreglo y fallaban.

Verificación (2027-01-01): `make test` y `make lint` en verde. E2E entera en 6 partes: 1.217 pasaron, 1 falló (`caracterizacion-dedupe-qr.spec.ts:188`, cobro por transferencia) y 1 no llegó a correr por esa falla; la spec entera, repetida sola tres veces, pasó las tres (4 de 4).

Aparte: «capturas de los 11 dibujos» de `configuracion-backup-drive.spec.ts`, que solo corre con `CAPTURAS_BACKUP`, se pasó de los 30 s. No se averiguó la causa ni si ya pasaba antes.
