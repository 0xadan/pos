# Revisión — T-PC6-21

Revisores: alcance, datos, seguridad, caja, pruebas

## Ronda 1 (2026-12-18)
- **Alcance:** sin bloqueantes. Falta 03-implementacion.md y ESTADO.md al día, y pruebas del adaptador/hardware de imagen → resueltos (03 escrito; pruebas de «un solo envío y sin pulso» en `hardware/servicio` e `impresora`).
- **Datos:** sin bloqueantes. `RowsAffected = 1` en baja y predeterminado; choque del índice de nombre → `ErrModeloRepetido`; error antes de procesar la lista; reloj unificado → corregidos. `deleted_at`: no aplica, la baja es `activo` final (ADR 0077).
- **Seguridad:** sin bloqueantes. IMPORTANTE: `NaN`, `Inf` y hexadecimales pasaban el chequeo de números → parser estricto único `numSVG` con pruebas. MENOR: atributos duplicados → rechazados (`svg_atributo`). Quedan como riesgo aceptado: un `rect` blanco posterior puede tapar el precio (no es de seguridad; se ve en la vista previa y en la prueba impresa) y el tope de 256 KiB mide el archivo subido, no el re-serializado.
- **Caja:** BLOQUEANTE (Enter en el buscador de producto imprimía o guardaba) → corregido y con e2e. IMPORTANTES: lector con «Modelos» abierto en Productos, frase de «Eliminar», Esc del buscador, hex sueltos → corregidos. El combo de la caja se maneja solo con mouse o táctil (para no sacarle el foco al lector): anotado como desvío.
- **Pruebas (riesgo alto):** 9 mutaciones, 5 sobrevivieron (re-verificación de versión y de estado bajo el candado, filtro de no pendientes, tope 1..20, `href` por atributo).

## Ronda 2
- Pruebas nuevas (`63ecf5bb`) matan las cuatro primeras, comprobadas a mano en copia temporal (0 sobrevivientes); la quinta es un mutante equivalente (`reHref` ya rechaza todo atributo `href` sobre los bytes crudos) y queda documentada en la prueba.
- Sin bloqueantes ni importantes abiertos.
