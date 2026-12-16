
## Tanda 1 — pruebas
Escritas antes del código (agente qa). Contratos y nombres elegidos donde el plan no los fija:

| Archivo | Cubre | Estado hoy |
| :--- | :--- | :--- |
| `frontend/src/lib/rubros.test.ts` | `claveRubro` / `clasesRubro` (D2): 7 rubros, acentos/mayúsculas, neutro, clases literales (`bg-rubro-<clave>-tinte`, `border-rubro-<clave>/40`, `bg-rubro-<clave>`, `text-rubro-<clave>`; neutro `bg-superficie-2 border-borde bg-tinta-2 text-tinta-2`) | rojo: no existe `./rubros` |
| `lib/iconoProducto.test.ts` | `iconoDe` (D4): 12 nombres `fiambre pan facturas verdura huevos oferta almacen bebida lacteo perfumeria balanza etiqueta`; genéricos 01–06, pesable por rubro, rubro, tipo, reserva | rojo: no existe el módulo |
| `lib/precioPanel.test.ts` | `piePrecio` (D3): `$12.000/kg · $1.200/100 g`, Verdulería, redondeo mitad lejos de cero, «Sin precio/kg», «Importe libre», común | rojo: no existe el módulo |
| `lib/panelRubros.test.ts` | `agruparPorRubro` (D1, D10): mismo rubro en una píldora, orden de primera aparición, sin rubro solo en Más usados, no muta | rojo: no existe el módulo |
| `stores/panel.svelte.test.ts` | helper `categoria()` ahora es su propio rubro (`rubroId=id`); 2 pruebas nuevas: agrupa al cargar; `pestanaActiva` fuera de rango → 0 | 1 roja por aserción (3 píldoras en vez de 2); la otra ya pasa (el store acota igual) |
| `e2e/caja-diseno-armado.spec.ts` (nuevo, para no chocar con tanda 0 en `caja-diseno.spec.ts`) | izquierda/derecha en 1366 y 1920, sin tarjeta envolvente, 3 columnas, botón ≥ 4,5 em, píldora ≥ 44 px, activa `marca` (rgb 18,63,51), Alt+1..5 por orden, foco en Código | listadas (compilan); rojo por aserción esperado, sin correr (candado e2e de la tanda 0) |
| `e2e/caja-pesables.spec.ts` | el test de «> 5 pestañas» pasa a 5 píldoras (rubros): «Bebidas y Copetín» y «Rotisería» (rubro Almacén) van dentro de Almacén (Alt+5); Alt+2 en Búsqueda no cambia | sin correr |
| `diseno/capturas.spec.ts` | estado `04b caja main almacen` → `caja-main` (Jamón 101, Queso cremoso 102, Salame milán 103 inyectados en Más usados; ticket de 5 ítems, uno elegido) | sin correr |

Contrato asumido (para dev): grupo de rubro = `CategoriaPanel` con `categoriaId = rubroId`, `categoriaNombre = rubroNombre`, `atajo` de su primera categoría; «sin rubro» = `rubroId <= 0` o nombre vacío.

Pendiente de la tanda: estados de captura `caja-vacia-vuelto`, `caja-error-codigo`, `caja-busqueda-campo`, `caja-mas`, `caja-teclas`, `caja-cobros-iluminado`, `cobro-efectivo` (son de tandas 2–4), y ajustar `caja-balanza`, `caja-modos`, `caja-espera`, `caracterizacion-atajos` solo si fallan por selector (no usan nombres de píldora de categoría).
Diferencias con el dibujo `Main` para el Dueño: la semilla da a «Oferta» el rubro Almacén (en la app sale azul; el dibujo la muestra neutra), y el ticket de la captura usa los productos del e2e (Coca, pack de cerveza, Rexona), no los del dibujo.

## Tanda 0 — tokens e Inter (dev-frontend)
**Archivos:** `frontend/package.json` y `pnpm-lock.yaml` (`@fontsource-variable/inter` 5.3.2 exacta, devDependency); `frontend/src/app.css` (`@font-face` propio con `url('@fontsource-variable/inter/files/inter-latin-wght-normal.woff2')`, sin alias en Vite: resolvió solo; valores de la guía §1; `--color-marca` #123F33 y `--color-marca-oscuro` #0C2D24 (hover; el valor lo elegí yo, la guía no lo da); 7 rubros color/tinte + `--color-rubro-neutro*` (#50564D / #EDE6D8); `--font-caja` con Inter; radios tarjeta 16 y modal 20; cabecera «Almacén»); `CLAUDE.md`; `CHANGELOG.md`; `docs/licencias/inter-OFL.txt` (LICENSE del paquete); `frontend/e2e/ayudas.ts` (`esperarLetra`, llamada al final de `abrirEmparejada`); `frontend/e2e/caja-diseno.spec.ts` (prueba nueva de la letra); `frontend/e2e/offline.spec.ts`. Sin Go.

**Mediciones** (`make build`, gzip -9): JS 250.223 B (base 250.586; tope 263.115), CSS 13.610 B (base 13.457; tope 16.000), woff2 48.368 B (igual a lo medido). El build emite una sola woff2 (`inter-latin-wght-normal-*.woff2`). El binario sirve el woff2 con 200 sin tocar Go (e2e). RAM y latencia no se midieron aparte: `prueba-ram` pasó en la corrida completa.

**Ajustes de pruebas:**
- La prueba nueva mira `.caja` y no `body` para la familia: el `body` usa `--font-sans` (por plan no cambia) y solo `.caja` usa `font-caja`. Además de lo del plan, controla que haya un solo `.woff2`.
- `offline.spec.ts` esperaba cero `@font-face` («Fuentes del sistema»); ahora espera exactamente `['Inter']`. Lo que controla (nada remoto) sigue en los pedidos ajenos y en el bloqueo de red de esa spec.
- No hizo falta tocar `cobro-medios-diseno` ni specs de `boundingBox`: pasaron con Inter.

**Resultados:** `make test`: solo fallan las pruebas de la tanda 1 que ya escribió qa (`iconoProducto`, `panelRubros`, `precioPanel`, `rubros`, `panel.svelte.test`); el resto pasa (3670). `make lint`: los 12 errores son de esos mismos archivos de prueba de tanda 1 (módulos que no existen aún). `make test-e2e` completo: 329 pasan; fallan `caja-diseno-armado` (4) y `caja-pesables` «Más usados… 7 pestañas» (modificada por qa a 5 píldoras), todas de tanda 1, y `offline` (ya ajustada y verde: `offline` + `caja-diseno` 16/16).
**Capturas:** `../pos-rediseno/t-dis-07/t0/`. Revisadas caja con ticket, cobro y productos de gestión en 1366×768: sin desbordes. Anotado: el pesable del panel envuelve «$12.000/kg · $1.200/100 g» en dos líneas con Inter (el armado de la tanda 1 lo rehace).
