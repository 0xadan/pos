# FIX-20270101-oferta-con-pin — La oferta guardada con PIN se apaga si el costo sube

| Campo | Valor |
| :--- | :--- |
| Fase actual | HECHA |
| Próximo paso | `make test`, `make lint` y e2e al final de la tanda; el push lo hace el Dueño |
| Commit base | 00c3c69e |

Propuesta 0193, punto (c), decidido por el Dueño: el PIN aprobó el costo de ese día, no uno nuevo.

- **Base:** migración 0153, `oferta_costo_autorizado`; las ya autorizadas toman el costo del día del PIN.
- **Backend:** `BajoCostoSinAutorizar` y `CostosVigentes` (`ofertas/dominio/apagado_autorizado.go`); los usan el apagado, la caja, la copia del celular y «Guardar» con ventas. Sin cambios de pantalla.
- **Documentos:** maestro v3.68 (RN-25, 7.2), enmienda al ADR 0153.
- **Revisor de dinero:** dos hallazgos bajos. Corregido: un costo aprobado cubría a otro producto fuera de un grupo. Documentado: en las ofertas viejas con costo estimado, ante la duda se apaga.

Las pruebas se escribieron antes del arreglo y fallaban.
