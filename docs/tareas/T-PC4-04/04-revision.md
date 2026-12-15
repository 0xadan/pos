# Revisión — T-PC4-04

Ronda 1 (alcance, pruebas con mutación, seguridad/datos). Sin bloqueantes.

| Hallazgo | Nivel | Resolución |
| :--- | :--- | :--- |
| Falta entrada en `FRONTEND-PENDIENTE.md` y `03-implementacion.md` sin la tanda 2 | importante | Corregido |
| Reglas de `cmd/server/salud.go` sin prueba (2 mutaciones sobrevivieron: `Activo`, `Reautorizar`) | importante | Corregido: `TestSaludAdaptadores_Reglas` (filtro de CUIT, conteo de alertas, copia de intentos y cola) |
| `ParsearConfigSalud` aceptaba `+5` y faltaban casos | importante | Corregido (se mantiene el parser a mano: `encoding/json` en el dominio rompe `TestContabilidad_DominioSinInfraestructura`) |
| `slog` registraba `err.Error()` de la fuente | menor | Corregido: solo el nombre de la fuente |
| Texto del resumen con `strings.Contains` y sin golden | menor | Aceptado |
| `TestAvisoCertificado` sin borde horario ART | menor | Aceptado |
| El resumen de WhatsApp lleva razón social y CUIT del propio local | menor | Aceptado (sin clientes ni secretos) |
