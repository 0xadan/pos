# Cierre — T-PC6-14

Mensaje de commit: `T-PC6-14: backup del Cierre Z sin pedir la frase del Dueño`

- La frase se carga una vez (dos veces escrita, con PIN, auditada); se guarda solo su clave derivada cifrada con la clave de datos (AAD `backup.clave_frase`), nunca la frase (ADR 0063).
- El Cierre Z crea el backup sin pedirla; sin frase cargada el turno cierra y avisa.
- Restaurar sigue pidiendo la frase; un backup viejo vuelve a la frase de su época y avisa.
- Pantallas pendientes en `docs/tareas/FRONTEND-PENDIENTE.md`. Cerrada salvo [Frontend].

## Pantalla (cierre)
Commit: «T-PC6-14: pantalla de la frase del backup y Cierre Z sin frase». Pendiente aparte: retirar `frase_backup` del backend (ver FRONTEND-PENDIENTE).
