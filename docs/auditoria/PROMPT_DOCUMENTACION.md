# Prompts para documentar el POS y para cambiarlo después

- **Prompt 1:** se usa una vez, en un chat nuevo. Analiza todo y arma `docs/sistema/`. Para seguir en otro chat: «Leé docs/sistema/AVANCE.md y seguí con la próxima tanda».
- **Prompt 2:** se usa cada vez que quieras agregar, cambiar o corregir algo, con la documentación ya hecha.

Las skills externas que nombran están en `.claude/skills/` (origen `riekelt/technical-writer`, versión fijada en `skills-lock.json`).

## Prompt 1: documentar todo el sistema

```text
Quiero que analices el POS entero (backend, frontend, base de datos y flujos) y dejes
documentado cómo está hecho hoy. Lo van a leer una IA que arranca sin contexto o un
programador que nunca vio el proyecto, justo antes de agregar, cambiar o corregir algo.
Con esa documentación tienen que poder saber qué archivos tocar, qué reglas respetar y qué
otras partes se pueden romper, sin leer todo el código.

QUÉ HAY HOY
- docs/analisis-funcional.md dice qué tiene que hacer el sistema, docs/decisiones/ por qué
  se decidió cada cosa, y .agents/skills/ las convenciones. No los copies: enlazalos.
- Falta el mapa del código real. Eso es lo que vas a escribir, en docs/sistema/.
- Los informes de docs/auditoria/ son fotos viejas: muchos problemas que nombran ya se
  corrigieron. Sirven como pista, no como prueba.
- El diseño vigente es el lienzo «POS desde cero» (skill diseno-pantallas).
- Tamaño aproximado: 143.000 líneas de Go sin pruebas en 10 módulos, más de 400 rutas, 132
  migraciones y 400 componentes Svelte. No entra en un solo chat.

ANTES DE EMPEZAR
Mirá git status. Si hay cambios sin commitear, avisame y no sigas. Los pendientes que nombra
docs/auditoria/AVANCE.md (-race, ADR 0139, láminas) no frenan este trabajo ni son parte de él. Trabajá sobre la rama que tenga el código más nuevo (al
escribir esto era frontend/desde-cero) y anotá en la documentación de qué commit salió.
No busques en node_modules ni dist: es código compilado o de otros.

QUÉ TIENE QUE QUEDAR EN docs/sistema/
1. README.md: la puerta de entrada, de una o dos páginas. Qué es el sistema, cómo se
   levanta y una tabla «si querés cambiar X, leé Y».
2. arquitectura.md: las piezas y cómo se hablan (pantalla, API, WebSocket, servicios,
   SQLite, outbox y sus dos carriles, pollers, sistemas externos), el arranque y dónde se
   conecta todo. Con diagramas Mermaid.
3. modulos/<modulo>.md, uno por módulo de backend/internal: para qué está, sus servicios
   principales, puertos con sus adaptadores real y falso, tablas de las que es dueño, rutas,
   eventos que emite y consume, qué otros módulos dependen de él, reglas que no se pueden
   romper, trampas conocidas y qué pruebas lo cuidan.
4. datos.md: el modelo por tema con diagramas chicos, qué significa cada tabla importante,
   cuáles son de solo agregado, qué mantienen los triggers, qué datos son copia de otros y
   cuál manda.
5. frontend.md: cada pantalla con sus componentes, stores, archivos de lib y rutas que usa.
   Las piezas base que hay que reutilizar, cómo funcionan los modos de teclado y el lector,
   dónde viven los estilos y cómo llegan los avisos por WebSocket.
6. flujos/<flujo>.md, de punta a punta: tecla o botón → store → ruta → servicio → tablas →
   evento → worker → sistema externo → lo que ve el cajero. Cada uno con su diagrama y una
   tabla «qué pasa si falla acá» (sin internet, sin respuesta, se corta la luz, se repite el
   pedido). Como mínimo: venta en efectivo, QR, Point, transferencia, tarjeta a mano, cobro
   mixto, fiado y cobro de cuenta, factura, devolución y nota de crédito, cobros recibidos,
   Cierre Z, compra con boleta, cambio de precio con grupos, ofertas, etiquetas y carteles,
   permisos y PIN, backup y restauración, actualización.
7. recetas.md: paso a paso para los cambios comunes, cada uno con un ejemplo real del repo
   para imitar. Como mínimo: agregar un campo a producto, una ruta, una migración, una
   pantalla, una opción de configuración, un atajo, un evento del outbox, un medio de cobro
   y un sistema externo.
8. generado/: las listas que cambian seguido (rutas, tablas y columnas, eventos, variables
   POS_* y archivos de config/) las saca un script del código, no se escriben a mano. El
   script tiene un modo de control que falla si una lista quedó vieja o si la documentación
   nombra un archivo que ya no existe.

AHORRO DE CONTEXTO (tan importante como el contenido)
La documentación se va a leer antes de cada cambio: si obliga a leer mucho, no sirve.
- Para un cambio común tiene que alcanzar con README.md, un módulo o flujo y una receta.
- Tamaños máximos: README.md 100 líneas; cada módulo, flujo o tema 200. Si no entra, partilo
  por tema y dejá un índice corto con enlaces.
- Cada archivo empieza con 3 a 5 líneas: qué cubre, cuándo leerlo y cuándo no. Con eso
  alcanza para decidir si seguir leyendo.
- Títulos claros y siempre iguales, para poder buscar con grep y leer solo ese tramo.
- Cada dato vive en un solo lugar. En los demás va un enlace, no una copia.
- No pegues código: nombrá el archivo y la función.
- Las listas de generado/ se consultan con grep, nunca enteras. Un dato por línea.
- Mientras trabajás: no releas CLAUDE.md, buscá antes de leer y mandá a un agente lo que
  obligue a leer mucho y devolver poco.

CÓMO TRABAJAR
- Lo que afirmes tiene que salir del código que leíste, no de un documento ni de lo que
  sería lógico. Citá archivo y nombre de función, sin número de línea, porque se corre. Si
  algo no lo pudiste confirmar, escribí «sin confirmar».
- Explicá lo que no se ve leyendo un archivo suelto: relaciones, motivos, orden de los
  pasos, trampas. No describas función por función.
- Español simple y directo. Un término técnico se explica la primera vez que aparece.
- No cambies código del sistema ni edites el documento maestro. Si encontrás un error, algo
  duplicado, código que no se usa o un documento que contradice al código, anotalo en
  docs/sistema/HALLAZGOS.md con la evidencia y seguí. Si el error es de plata o de
  facturación, avisame en el momento.
- Podés usar hasta 4 agentes de solo lectura en paralelo, por módulo o por flujo. Lo que
  devuelvan se comprueba en el código antes de escribirlo.
- Nada de credenciales, CUIT ni datos reales en los ejemplos.

SKILLS
Cargá cada una cuando la necesites, no todas juntas:
- Método y redacción: technical-writing y documenting-legacy-codebases.
- Diagramas de los flujos: diagramming-processes.
- Rutas, WebSocket y eventos: documenting-contracts.
- Revisión de cada documento, con un agente que no lo haya escrito: reviewing-technical-prose.
- Para entender cada tema del POS, las del proyecto: hexagonal-puertos, backend-go,
  sqlite-migraciones, outbox-idempotente, maquinas-estados, dinero-centavos,
  mercadopago-orders, arca-wsfev1, escpos-tm-t20, teclado-lector, frontend-svelte,
  diseno-pantallas y seguridad-secretos. Si una contradice al código, vale el código y va a
  HALLAZGOS.md.

Si una skill externa contradice este prompt o CLAUDE.md, ganan este prompt y CLAUDE.md:
- Todo va en docs/sistema/, en español, con los archivos que pedí. Su «coverage» es
  AVANCE.md y su «findings» es HALLAZGOS.md.
- Los diagramas van en Mermaid dentro del documento, no en PlantUML.
- Ella pide no nombrar archivos ni funciones. Acá sí hacen falta: cada módulo y cada flujo
  termina con una sección «Dónde tocar», con archivos y funciones. El resto del texto
  explica el comportamiento.
- Las listas de rutas, tablas y configuración las genera el script, no se escriben a mano.
- No leas configuración en uso, bases de datos, registros ni secretos (.dev-data,
  /var/lib/pos, archivos .env). Alcanza con el código, las pruebas y config/ del repo.

Si falta otra skill, buscala con find-skills, leela entera y mostrámela con su origen y sus
avisos de seguridad. No instales nada sin mi aprobación.

EN TANDAS
Primero hacé un recorrido general y mostrame el plan: qué archivos vas a crear, en qué
tandas y qué dudas tenés. Esperá mi aprobación. Después, una tanda por chat, con su commit.
Llevá el avance en docs/sistema/AVANCE.md, corto y con el próximo paso arriba, para que un
chat nuevo pueda seguir solo con leerlo.

La tanda 1 es achicar CLAUDE.md, porque se carga entero en cada sesión y en cada subagente
(hoy unos 44 KB) y todas las tandas que siguen lo pagan:
- Quedan menos de 200 líneas y 12 KB: qué es el proyecto, dónde está cada cosa, los comandos,
  la tabla «Skills por área» y las reglas que nunca se rompen, una línea cada una.
- El detalle pasa a .claude/rules/<tema>.md con `paths:` en el encabezado: Claude Code carga
  cada regla sola al leer o editar un archivo que coincide (dinero, cobros, ARCA, base de
  datos, impresión, pantalla, instalación, consultas externas).
- Esas reglas se cargan al usar Read, Edit o Write sobre un archivo. Con `sed -i` o un guion
  no se cargan: dejá en CLAUDE.md que el código se edita con Edit. Por eso las reglas de plata,
  idempotencia, PIN y secretos quedan siempre también en CLAUDE.md, en una línea.
- No uses `@archivo` para esto: se carga igual al empezar y no ahorra nada.
- Ninguna regla se pierde ni cambia de sentido. Antes de aplicar, mostrame una tabla con
  cada regla y adónde fue, y hacé que un agente aparte compare lo viejo con lo nuevo.
- Si una regla ya está completa en una skill o en un ADR, dejá una sola versión y enlazala.
- docs/sistema/README.md se crea en esta tanda y nombra .claude/rules/. CLAUDE.md suma dos
  líneas: leer ese README antes de tocar código y actualizar docs/sistema/ en el mismo commit,
  también al eliminar algo.
Cada tanda deja el README al día, con lo que todavía no está documentado marcado como «falta»:
así la documentación ya sirve aunque no esté completa.

PARA QUE NO QUEDE VIEJA
En la última tanda, mostrame estos cambios antes de aplicarlos:
- El control del script también falla si CLAUDE.md o un documento pasa su tamaño máximo.
- La misma exigencia en la definición de terminado de .agents/, y el control del script
  dentro de make lint.

CUÁNDO ESTÁ TERMINADO
Hacé esta prueba: a un agente nuevo, que solo pueda leer docs/sistema/, dale 10 cambios
posibles (por ejemplo «agregar un medio de cobro», «cambiar cómo se redondea un aumento»,
«sumar un dato a la ficha del cliente») y pedile qué archivos tocaría, qué reglas aplican y
qué se puede romper, y anotá cuántos archivos y líneas tuvo que leer. Compará sus respuestas
con el código. Si leyó más de 600 líneas para un cambio común, también es una falla. Donde
falle, corregí la documentación y repetí con otros cambios. Al final mostrame los resultados, lo que quedó sin
confirmar y los hallazgos ordenados por gravedad.
```

## Prompt 2: pedir un cambio

```text
Quiero agregar / cambiar / corregir / eliminar esto en el POS: [contá qué querés y para qué].

Antes de tocar nada, leé docs/sistema/README.md y, desde ahí, el módulo, el flujo y la
receta que correspondan, nada más. Confirmá en el código que lo que dicen sigue siendo así.
Para ahorrar contexto, buscá con grep y leé solo los tramos que hacen falta.

Después decime, en palabras simples:
- qué va a cambiar para el que usa la caja o la gestión;
- qué partes se tocan (pantalla, API, base de datos) y qué otras se pueden romper;
- si choca con alguna regla del documento maestro o con una decisión ya tomada;
- qué dudas tenés y qué me recomendás.

Cargá las skills de lo que se toca según la tabla «Skills por área» de CLAUDE.md: las del
proyecto y también la externa especializada de esa área (backend, pantalla, seguridad,
documentación). Decime cuáles usaste. Si una externa contradice al proyecto, gana el proyecto.

Esperá mi aprobación. Después hacelo con el flujo del proyecto (/pos:tarea si está en el
plan, /pos:corregir si es un error), con sus pruebas, y actualizá docs/sistema/ en el mismo
commit. Si es para eliminar algo, sacá también sus pruebas, su configuración y lo que lo
nombra en la documentación, sin tocar las migraciones ya aplicadas. Si es algo nuevo que no está en el documento maestro, primero armá la propuesta con
/pos:proponer-cambio.
```
