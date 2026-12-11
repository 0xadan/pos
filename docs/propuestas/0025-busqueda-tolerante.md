# Propuesta 0025 — Búsqueda de productos tolerante a errores y con sinónimos

- Estado: **aprobada (2026-12-10)**, pendiente de aplicar al documento maestro
- Detectada en: pedido del Dueño (2026-12-10), revisión de ideas. No es parte de una tarea en curso.
- Sección del documento maestro: 2.1 (RF-87 nuevo; RF-01 sin cambios), 3 (RNF-01), 6 (HU-01, escenario `@PC-5` nuevo), 7.2 (`SINONIMO` nueva), 8.1 (CP-64 y CP-65), 8.2, 9, 10.3, 10.5, 11.

## Motivo

En la caja se busca por nombre con `A` y `M` (RF-01, hecho en T-PC1-13, ADR 0015). Hoy la búsqueda ya:

- ignora mayúsculas y tildes (`ñ` → `n`);
- acepta las palabras en cualquier orden;
- encuentra cada palabra en cualquier parte del nombre o la marca («coca 2» ya trae «Coca Cola 2,25 L»).

Lo que falta, y lo que pide el Dueño:

- **Errores de tipeo.** «yerva», «galletistas» o «lavandian» no traen nada. El cajero tiene que borrar y volver a escribir con el cliente esperando.
- **Sinónimos.** El cliente pide «cloro» y el producto se llama «Lavandina Ayudín». Pide «gaseosa» y el nombre dice «Bebida cola». Pide «fiambre» y quiere ver todo lo de la fiambrería.
- **Orden útil.** Hoy, después de los códigos, los resultados salen en orden alfabético. Lo que más se vende debería salir primero.

Todo tiene que andar **sin internet y sin IA**. S7 dice que el LLM nunca participa del cobro, y buscar un producto es parte del cobro.

## Texto actual

RF-01 (2.1):
> | **RF-01** | Registrar ventas por lector, búsqueda por nombre/código y panel de botones rápidos. | Must | PC-1 | OBJ-01 |

RNF-01 (3):
> | **RNF-01** | Rendimiento | Escaneo y agregado < 300 ms; consultas SQLite < 10 ms. |

RN-20 (4), que **no cambia**:
> * **RN-20 (Orden de búsqueda de códigos):**

Encabezado de HU-01 (6):
> * **HU-01 — Venta rápida por escaneo, genéricos y atajos** *(RF-01, RF-27, RF-28, RF-29, RF-31, RF-59, RF-60, RN-15, RN-20)*

Fila de OBJ-01 en 8.2:
> | **OBJ-01** | RF-01 a 05, 26 a 33, 35, 39, 46, 47, 52, 60, 63, 67, 68, 76 | RN-06, 08, 13, 15, 20, 21, 22 | HU-01 a 04, HU-13, HU-15, HU-17, HU-18, HU-19 | CP-01 a 04, 16, 20, 25, 30, 31, 34, 37, 38, 40, 41, 45, 46 |

Fila de PC-5 en 9:
> | **PC-5 Ofertas, analítica y costos** | RF-14, 16, 22, 41, 48, 51, 52, 56 (PC), 57 (PC), 72, 73 | Una oferta creada, aplicada en caja y publicada en menos de 5 minutos desde la PC; ≥ 50% del monto vendido con costo real. |

Fila de Productos en 11:
> | Productos | ABM, códigos, pesables/PLU, categorías y rubros, historial, aumento masivo, etiquetas | PC-1 |

No hay sinónimos en 7.2 ni en 10.5.

## Texto propuesto

**2.1, requisito nuevo** (después de RF-30):

> | **RF-87** | **Búsqueda tolerante** por nombre (`A` y `M`), sin internet y sin IA. Además de lo de RF-01 (sin mayúsculas ni tildes, palabras en cualquier orden): (1) **prefijos**: cada palabra puede ser el comienzo de una palabra del producto («coca 2» → «Coca Cola 2,25 L»); (2) **errores de tipeo**: las palabras de 4 a 7 letras admiten 1 error y las de 8 o más, 2 (letra de más, de menos, cambiada o dos letras invertidas). Las palabras de 1 a 3 letras y las que tienen números no admiten errores; (3) **sinónimos** editables por el Dueño: una palabra puede equivaler a otra en los dos sentidos («lavandina» ↔ «cloro») o en uno solo, o llevar a una categoría («fiambre» → Fiambrería). **Orden:** primero los códigos (exacto y prefijo, como hoy). Después, por nombre: palabras exactas, prefijo, contenida en otra palabra (como hoy), y por último por error de tipeo o por sinónimo. Dentro de cada grupo, primero los más vendidos: tickets distintos en los últimos `busqueda.dias_mas_vendidos` días, recalculado al abrir la caja. Después, por nombre y por id. No cambia la búsqueda por código (`B`, RN-20) ni el lector. | Should | PC-5 | OBJ-01 |

**3, RNF-01:**

> | **RNF-01** | Rendimiento | Escaneo y agregado < 300 ms; consultas SQLite < 10 ms. **Búsqueda por nombre, incluida la tolerante (RF-87): resultados en pantalla < 300 ms desde la última tecla, con 4.000 productos en la PC del local; el backend responde en < 50 ms.** |

**6, HU-01.** Al encabezado se suma RF-87:

> * **HU-01 — Venta rápida por escaneo, genéricos y atajos** *(RF-01, RF-27, RF-28, RF-29, RF-31, RF-59, RF-60, RF-87, RN-15, RN-20)*

Y se agregan dos escenarios al final del bloque Gherkin:

```gherkin
  @PC-5
  Escenario: Búsqueda con un error de tipeo
    Dado que la caja está abierta y existe "Yerba Playadito 1 kg"
    Cuando presiono "M" y escribo "yerva playadito"
    Entonces "Yerba Playadito 1 kg" aparece en los resultados en menos de 300 ms
    Y los productos que coinciden sin errores aparecen antes

  @PC-5
  Escenario: Búsqueda por sinónimo
    Dado que el Dueño cargó el sinónimo "cloro" ↔ "lavandina"
    Y existe "Lavandina Ayudín 1 L"
    Cuando presiono "M" y escribo "cloro"
    Entonces "Lavandina Ayudín 1 L" aparece en los resultados
    Y ninguna consulta sale a internet
```

**7.2, tabla nueva** (de catálogo, editable; no es de solo agregado):

```
    SINONIMO {
        int id PK
        string termino "normalizado: minúsculas, sin tildes"
        string tipo "PALABRA | CATEGORIA"
        string equivalente "solo PALABRA, normalizado"
        int categoria_id FK "solo CATEGORIA"
        boolean ambos_sentidos "solo PALABRA"
        boolean activo
    }
```

Relación: `CATEGORIA ||--o{ SINONIMO : se_busca_por`. Un `UNIQUE` sobre (`termino`, `tipo`, `equivalente`, `categoria_id`) evita filas repetidas.

**8.1, casos de prueba:**

> | **CP-64** | Búsqueda tolerante y orden | 4.000 productos; «Coca Cola 2,25 L» vendida en 30 tickets y «Coca Cola 1,5 L» en 5 | «coca 2» trae primero «Coca Cola 2,25 L» (prefijo). «coca» pone primero la más vendida. «yerva» trae las yerbas, después de cualquier coincidencia sin error. «az» no tolera errores. Con el lector, un EAN se busca igual que hoy (RN-20). Todo en < 50 ms en el backend, sin red. | Positivo |
> | **CP-65** | Sinónimos | Sinónimo «cloro» ↔ «lavandina» y «fiambre» → Fiambrería | «cloro» trae las lavandinas y «lavandina» trae lo que diga cloro. «fiambre» trae los productos de Fiambrería. Al desactivar el sinónimo deja de aplicarse en la próxima búsqueda. Un sinónimo no agrega nada al ticket por sí solo. | Positivo |

**8.2:** la fila de OBJ-01 suma RF-87 y CP-64 y 65:

> | **OBJ-01** | RF-01 a 05, 26 a 33, 35, 39, 46, 47, 52, 60, 63, 67, 68, 76, 87 | RN-06, 08, 13, 15, 20, 21, 22 | HU-01 a 04, HU-13, HU-15, HU-17, HU-18, HU-19 | CP-01 a 04, 16, 20, 25, 30, 31, 34, 37, 38, 40, 41, 45, 46, 64, 65 |

**9, PC-5:**

> | **PC-5 Ofertas, analítica y costos** | RF-14, 16, 22, 41, 48, 51, 52, 56 (PC), 57 (PC), 72, 73, 87 | Una oferta creada, aplicada en caja y publicada en menos de 5 minutos desde la PC; ≥ 50% del monto vendido con costo real. |

**10.3, fila nueva:**

> | 10/12/2026 | Búsqueda tolerante a errores y con sinónimos, sin IA y sin internet (RF-87). El orden de los resultados pone primero lo que más se vende. |

**10.5, valor nuevo:**

> `"busqueda": { "tolerante": true, "dias_mas_vendidos": 30 }`
>
> Con `tolerante: false` la búsqueda vuelve a ser la de RF-01 (sin errores ni sinónimos), pero mantiene el orden por más vendidos.

**11, Productos:**

> | Productos | ABM, códigos, pesables/PLU, categorías y rubros, historial, aumento masivo, etiquetas, **sinónimos de búsqueda (PC-5)** | PC-1 |

La pantalla de sinónimos es una lista con alta, edición y desactivación, con botones visibles (ADR 0028). Tiene un campo de prueba: el Dueño escribe una palabra y ve qué traería la búsqueda.

## Diseño (para el ADR)

**Dónde se busca hoy** (lectura de `backend/internal/catalogo`):

- `dominio/busqueda.go`: `NormalizarTexto` (minúsculas, sin tildes, `ñ` → `n`) y `CoincideTodas` (cada palabra como subcadena). `OrdenarYRecortar` ordena por código exacto, código prefijo y nombre, con un tope de 50.
- `adaptadores/sqlite/busqueda.go`: `ListarCandidatos` hace un prefiltro con `LIKE` por palabra, con las letras con variante como comodín, y el filtro fino corre en Go.
- El prefiltro `LIKE` **no sirve para errores de tipeo**: «yerva» nunca pasa el `LIKE '%yerv_%'` de «yerba». Por eso hace falta otro mecanismo de candidatos.

**Opciones de motor** (las decide un ADR nuevo, con medición en la PC del local):

1. **Índice en memoria en Go (recomendada).**
   - Al arrancar se cargan los productos vendibles con nombre, marca y categoría ya normalizados. Con 4.000 productos son 1–2 MB, poco frente a los 100 MB de RNF-02.
   - Se arma un índice de trigramas por palabra. Para cada palabra buscada se toman las palabras del catálogo con suficientes trigramas en común y se confirma con distancia de edición acotada (Damerau-Levenshtein, cortando al pasar el máximo).
   - El índice se actualiza cuando cambia el catálogo (alta, edición, baja, importación). El backend es el único que escribe y se entera en el mismo proceso.
   - No necesita migración ni dependencias nuevas, y es fácil de probar con tablas.
2. **FTS5 de SQLite con tokenizador `trigram`.**
   - Está disponible: `modernc.org/sqlite` v1.63.0 trae SQLite 3.54.1 compilado con `-DSQLITE_ENABLE_FTS5`, y el tokenizador `trigram` está incluido en el build de linux/amd64 (verificado en el código generado del módulo).
   - Pero FTS5 no mide errores. Solo encuentra subcadenas de 3 letras o más, así que igual hace falta la distancia de edición en Go.
   - Suma una tabla virtual, triggers de sincronización y una migración. `spellfix1` no está compilado.
   - Queda como plan B si el índice en memoria no cumple.
3. **LIKE con más comodines.** Descartada: no cubre letras de más o de menos, y con muchos comodines trae casi todo el catálogo.

**Más vendidos.** Se calcula una sola vez al abrir la caja, con la misma idea que «Más usados» de RF-63 (tickets distintos en una ventana móvil), pero sobre todos los productos. Queda en memoria hasta la próxima apertura, así la búsqueda no consulta ventas en cada tecla.

**Sinónimos.**
- Se aplican a la palabra buscada ya normalizada, por igualdad o prefijo, nunca con errores, para que sean predecibles.
- Una palabra con sinónimo se busca como «ella o sus equivalentes».
- Lo que entra por sinónimo va al último grupo del orden, igual que los errores.
- Se recargan al guardar cambios.

**Qué no cambia:**
- RN-20 y el lector: un código tecleado o escaneado sigue el orden de siempre.
- La búsqueda `B` (referencia) no admite errores.
- La búsqueda por código dentro de `A` sigue siendo exacta o por prefijo.
- No hay estados nuevos ni eventos de outbox. La búsqueda sigue siendo solo lectura y offline.

## Impacto

- **Requisitos y CP:** RF-87, CP-64 y CP-65 nuevos. RNF-01 cambia de texto. HU-01 suma RF-87 y dos escenarios `@PC-5`. RF-01, RF-30 (consultor `V`, solo por código) y RN-20 no cambian. S7 no cambia, porque la IA no participa.
- **Etapa PC-5, por qué:**
  - La búsqueda actual ya alcanza para reemplazar a StarPOS (PC-4).
  - El orden por más vendidos necesita historia de ventas propia, que recién hay después de semanas de uso.
  - Va junto con el ranking de RF-22 (T-PC5-06) y puede reusar su consulta.
  - Si el Dueño lo quiere antes, nada técnico lo impide: no depende de PC-2 a PC-4.
- **Tarea nueva del plan (no ampliación):**
  - **T-PC5-11 Búsqueda tolerante y sinónimos** (RF-87). *Acepta:* CP-64, CP-65 y los escenarios `@PC-5` de HU-01.
  - Va después de T-PC5-06.
  - Es tarea nueva porque T-PC1-13 ya está cerrada y tildada en el plan, y porque suma una tabla, una pantalla y un ADR.
- **Modelo de datos y migración:** tabla nueva `SINONIMO` en 7.2. Hace falta una migración nueva, solo hacia adelante, con su `UNIQUE`. Con el índice en memoria no hace falta más. Con FTS5 se sumaría la tabla virtual y sus triggers en la misma migración.
- **ADR:** uno nuevo, «Motor de búsqueda tolerante». Cubre el índice en memoria o FTS5 con medición en la PC del local, la regla de errores por largo de palabra, el orden y la actualización del índice. Reemplaza en parte a ADR 0015: el orden alfabético pasa a «más vendidos» y el prefiltro `LIKE` deja de ser el único camino. También cierra el seguimiento de la excepción de RNF-01 de ADR 0015, si el índice baja esos casos.
- **RN-21:** sin cambios. Editar sinónimos no toca dinero, precios ni cobros. **A decidir por el Dueño:** si quiere que quede en la auditoría, sin PIN, como un cambio de catálogo.
- **Código ya hecho:**
  - `catalogo/dominio/busqueda.go` (`Coincidencia`, `OrdenarYRecortar`) suma los grupos nuevos.
  - `catalogo/adaptadores/sqlite/busqueda.go` deja el prefiltro `LIKE` como respaldo o lo reemplaza por el índice.
  - Las rutas `GET /api/caja/busqueda` no cambian de contrato. Como mucho, cada fila suma por qué coincidió (`error` o `sinonimo`) para mostrarlo en gris.
  - Los atajos y `config/atajos.json` no cambian.
  - Sin cambios en PC-2.

## Alternativas

- **Dejarla como está.** Funciona sin errores de tipeo. El cajero corrige a mano y los sinónimos se reemplazan cargando la palabra en el nombre del producto («Lavandina (cloro) Ayudín»). Es lo más barato, pero ensucia los nombres que salen en el ticket y en las etiquetas.
- **Solo sinónimos, sin errores de tipeo.** Es más simple: el `LIKE` actual alcanza y no hace falta un motor nuevo. No resuelve «yerva».
- **Búsqueda con IA o embeddings.** Descartada: S7 prohíbe la IA en el cobro, necesita internet o un modelo local pesado para una PC de 8 GB con HDD, y no es predecible.
- **Fonética (Soundex o similar).** SQLite la trae (`-DSQLITE_SOUNDEX`), pero está pensada para el inglés y falla con nombres en castellano. Descartada.
- **Hacerla en PC-1/PC-2 como corrección de T-PC1-13.** No es un error de esa tarea, que cumplió su alcance. Mezclarla con PC-2 (Mercado Pago) amplía el alcance de la etapa en curso.
