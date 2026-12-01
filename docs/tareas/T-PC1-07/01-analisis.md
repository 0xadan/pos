# Análisis — T-PC1-07 Categorización con IA

## Tarea (del plan)
> Puerto LLM + adaptador real + falso; clave del LLM guardada cifrada; sugerencias de rubro, categoría y marca con revisión antes de guardar (RF-62).
> *Acepta:* con el adaptador falso, nada se guarda sin confirmar; la clave nunca aparece en logs ni en la API.

Sin [Persona] ni [Bloquea]. Etapa PC-1. Solo backend (no hay frontend hasta T-PC1-08).

## En alcance
| ID | Parte de esta tarea |
| :--- | :--- |
| RF-62 | Total en backend y API. El botón "Sugerir categorías" va con el frontend. |
| HU-05 | Solo el escenario `@PC-1` "Categorización asistida". |
| RNF-06 | El LLM se llama solo a pedido: nunca al importar ni en segundo plano. |
| S7 | Nada de caja depende de este módulo. |
| RNF-04 | Clave cifrada (AES-256-GCM, clave de datos), nunca en logs. |
| RNF-07 / RNF-08 / 10.1 | Puerto + adaptador real + falso en `compras_ia`. |
| RNF-10 / 10.5 | Respetar `ia_module_enabled`; cambiarlo es de T-PC1-24. |
| 7.2 | Se aplica sobre `producto.categoria_id` y `producto.marca`; el rubro sale de la categoría. |
| RN-21 | Cambiar la clave: "cambio de configuración" (PIN + auditoría), ver pregunta 3. |

## Criterio *Acepta* (no hay CP propio de RF-62)
- Sugerir no escribe nada; confirmar un subconjunto aplica solo ese.
- La clave no aparece en `slog`, incluso con 401 (con eco de la clave) y 5xx simulados con `httptest`.
- Ninguna respuesta HTTP contiene la clave.
- Cifrada en reposo y se descifra después de reiniciar.
- Adaptador real probado contra `httptest.Server`: clave solo en la cabecera, respuestas malformadas descartadas.

## Reglas de CLAUDE.md
Secretos cifrados y fuera de repo/logs; pruebas sin credenciales reales; hexagonal; todo por API; solo 127.0.0.1 (la salida al proveedor es la única llamada externa); sin internet falla con mensaje claro y no toca nada; migraciones solo hacia adelante; dependencia nueva requiere aprobación; mensajes en rioplatense; CHANGELOG. No aplican dinero, teclado, impresora ni outbox.

## Fuera de alcance
Pantalla Importador y grilla de revisión (frontend); Configuración (T-PC1-24); alta por EAN (T-PC1-20); PostgreSQL (T-PC1-27); fotos (T-PC5-04); boletas (T-PC5-09); listas de corredores (T-PC6-01); textos de ofertas (PC-5); `CUIT_RUBRO` (PC-3). El puerto no adelanta métodos multimodales.

## Dependencias
Usa `cifrado.Cifrador` (el ADR 0006 prevé el propósito `llm.clave_api`), `registro.Secreto`, `usuarios.RequierePIN`, auditoría, catálogo (T-PC1-05/06), `shared/flags`.

## Preguntas bloqueantes
1. Proveedor y modelo de LLM (el documento solo dice "LLM Multimodal"). Modelo en configuración.
2. Dónde guardar la clave cifrada (7.2 no tiene entidad): a) tabla nueva de secretos, migración 0004, viaja en el backup (recomendado, con ADR); b) archivo en `secretos/`.
3. Cómo se carga y si pide PIN: a) API de solo escritura con PIN y auditoría + estado `configurada`; b) subcomando sin eco; c) ambas (recomendado).
4. ¿Categorías o rubros nuevos? a) rubros solo existentes, categorías nuevas se crean al confirmar (recomendado); b) todo solo existente; c) libre.

## No bloqueantes (se toma la recomendación; se muestran en el plan)
5. Se sugiere sobre activos en "General" (filtro opcional); nunca genéricos 01–09.
6. Cambiar un valor ya cargado viene destildado.
7. Sin estado: no se guardan sugerencias pendientes.
8. Pedido sincrónico por lotes (~50, configurable), paginado.
9. Categoría nueva: margen provisorio 3000 pb.
10. Se devuelve `confianza_pb` informativa.
11. Confirmación en una transacción por lote; ítems inválidos o cambiados se informan y no se aplican.
12. No se audita el cambio de categoría/marca (RN-21 no lo lista).
13. Modelo, endpoint, lote y timeout en `config/ia.json`.
14. Mensajes: «Falta cargar la clave de la IA.» / «La IA está desactivada.» / «No se pudo conectar con la IA. Probá más tarde.» / «La IA rechazó la clave. Revisala en Configuración.»
15. La clave se puede reemplazar y borrar (vaciar), con PIN y auditoría.
16. Prueba con clave real: manual y opcional del Dueño, fuera de `make test`.

## Riesgos
- El proveedor puede devolver parte de la clave en un error: no loguear cuerpos ni cabeceras crudas.
- Los nombres del CSV van al prompt: validar toda la salida (ids del lote, rubro de la lista, largos 100/60, sin campos extra).
- Costo (~4.000 productos): tope por llamada, sin reintentos en bucle.
- Un rubro mal asignado afecta la facturación en PC-3: la revisión es obligatoria.
- Privacidad: solo se envía nombre, marca y categoría del producto.
