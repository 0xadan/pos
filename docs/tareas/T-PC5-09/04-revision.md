# Revisión — T-PC5-09 (riesgo alto, 1 ronda)

| Revisor | Resultado |
| :--- | :--- |
| revisor-alcance | sin bloqueantes ni importantes |
| revisor-dinero | 2 importantes (unidad de la boleta contra el tipo del producto; «1.250 kg» ambiguo) → corregidos: motivo `unidad_distinta` y cantidad con peso `.ddd` sin coma = sin cantidad (`dominio/boleta.go`) |
| revisor-datos | 1 importante (la purga borraba la foto si fallaba la consulta de la compra) → corregido: `Purgar` conserva la foto y devuelve el error; 1 importante aceptado (carrera confirmar/purgar a las ~24 h: la compra queda guardada y sale `aviso_foto`) |
| revisor-seguridad | sin bloqueantes ni importantes |
| revisor-pruebas | 9 mutaciones, 1 sobrevivió (ceros a la izquierda en miles) → corregido con casos «01.150», «0.150», «00.500.000» |

Abiertos (menores, aceptados): `fsync` del temporal de la foto, temporales huérfanos, comparar proveedor de la lectura con el de la confirmación, `normalizarPack` redondea (coherente con RF-65; el plan decía «división entera»).
