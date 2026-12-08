# Análisis — T-PC1-25

## Alcance
- `VACUUM INTO` al confirmar el Cierre Z.
- Paquete local con base, configuración, plantillas y clave de datos envuelta.
- Cifrado de paquete con Argon2id desde la frase del Dueño.
- Restauración técnica local y aviso mensual de restauración de prueba.
- CP-44 y `< 15 minutos` de RNF-11.

## Fuera de alcance
- Google Drive (T-PC4-03).
- Avisos diarios, salud y resumen (PC-4).
- Restauración física en otra PC: validación final.
- Credenciales reales o pruebas con `/var/lib/pos`.

## RF, CP y reglas
- RF-25/PC-1: backup al cierre Z.
- RN-07: paquete local y cifrado después de confirmar el Z.
- RNF-11: restauración rápida y recuperación de la clave envuelta.
- RNF-04: clave de datos local AES-256-GCM; la frase solo sirve para backups/restauración.
- CP-44: frase correcta restaura ventas; frase incorrecta no abre el backup.
- El backup falla sin tocar ventas ni el estado confirmado del Z.
- Las pruebas usan bases temporales, frases sintéticas y carpetas temporales.

## Dependencias
- T-PC1-03: SQLite WAL y outbox.
- T-PC1-04: clave de datos, cifrado y derivación.
- T-PC1-18: evento/estado confirmado del Cierre Z.
- T-PC1-24: rutas de configuración y plantillas vigentes.
- `backend/internal/backups/doc.go` no tiene implementación.

## Decisiones pendientes del plan
- Formato versionado único con manifiesto autenticado.
- Clave aleatoria del paquete, sal y parámetros Argon2id en metadatos.
- Aviso mensual sin bloquear caja.
- Un fallo posterior al Z se registra y avisa, sin revertir el cierre.
- Comando/API local para restaurar con PIN del Dueño según RN-21.

## Huecos
- Ninguno bloqueante para comenzar el plan técnico.
