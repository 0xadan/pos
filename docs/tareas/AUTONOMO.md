# Modo autónomo — control y bitácora

Lo lee el flujo `autonomo` (`/pos:autonomo`) al empezar cada iteración del loop. El Dueño lo puede editar en cualquier momento.

| Campo | Valor |
| :--- | :--- |
| Estado | ACTIVO |
| Límite | |

- **Estado:** `ACTIVO` sigue; `PARAR` termina el loop al empezar la próxima iteración (la tarea en curso termina su fase y queda registrada).
- **Límite:** ID de la última tarea a hacer (ej. `T-PC3-05`). Si está vacío, vale el argumento del `/loop`.

## Para el Dueño
- (nada todavía)

## Para revisar (decisiones del Dueño delegado)
- (nada todavía)

## Bitácora
| Fecha | Tarea | Resultado | Commit | Pruebas | Notas |
| :--- | :--- | :--- | :--- | :--- | :--- |

## Resumen
- (se completa al terminar el loop)
