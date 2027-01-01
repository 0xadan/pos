# FIX-20270101-sorteo-detalles — «Canal» en el cupón y reanudar un sorteo terminado

| Campo | Valor |
| :--- | :--- |
| Fase actual | HECHA |
| Próximo paso | `make test`, `make lint` y e2e al final de la tanda; el push lo hace el Dueño |
| Commit base | 8580b79f |

Propuesta 0197, dos puntos decididos por el Dueño (RF-100, RN-32).

- **Cupón:** con un enlace de canal dice «Entrá al canal de WhatsApp», en el papel y en la vista previa.
- **Reanudar:** un suspendido con las compras terminadas y números entregados se reanuda con PIN para elegir el ganador. No entrega números nuevos. Se permite aunque haya otro sorteo programado o en marcha, porque ya no compite con él.
- **Textos:** las ventanas de suspender y reanudar dicen lo nuevo.
- **Documentos:** maestro v3.69 (RF-100, RN-32, 7.4).

Las pruebas se escribieron antes del arreglo y fallaban. Siguen pendientes las láminas de T-NUE-161.
