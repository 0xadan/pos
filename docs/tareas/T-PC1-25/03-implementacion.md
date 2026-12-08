# Implementación — T-PC1-25

- Prueba roja: `backend/internal/backups/paquete_test.go` falló por símbolos inexistentes.
- Verde: paquete binario versionado, `VACUUM INTO`, tar cifrado AES-GCM y restauración autenticada.
- Verde: frase incorrecta rechazada y base/clave restauradas en carpeta temporal.
- Verde: aviso mensual a 30 días con reloj de prueba.
- Verde: `POS_DIR_BACKUPS` configurable.
- Verde: Cierre Z recibe la frase del Dueño y lanza backup después del commit.
- Verde: frontend pide la frase durante la confirmación del Cierre Z.
- Comandos verdes: pruebas backend dirigidas y Vitest (1454).
