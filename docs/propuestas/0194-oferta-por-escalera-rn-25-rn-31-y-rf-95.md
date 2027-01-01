# Propuesta 0194 — Oferta por escalera: RN-25, RN-31, 7.2 y RF-95

- Estado: aprobada (2027-01-01, por delegación del Dueño) y aplicada en v3.67
- Detectada en: T-NUE-158
- Sección del documento maestro: RN-25, RN-31, RF-95, 7.2 (entidad `OFERTA`)

## Resolución (2027-01-01)
Cada punto se comprobó contra el código. Donde el texto propuesto no coincidía, el maestro dice lo que hace el código.


- Aplicados los puntos 1 a 4. Corregido el 4: la copia del celular lleva título, vigencia y días también de la oferta por categoría y del descuento por monto, no solo de la escalera.
- 5.1 y 5.3 quedan como están en el sistema, sin texto en el maestro. 5.2 se aplicó en RN-31: el aviso lo ve también el Cajero, sin costo ni margen.

## Motivo
- (a) RN-25 no dice qué pasa con una escalera cuando un escalón queda bajo el costo. Cada escalón es un precio distinto: si se dejan algunos prendidos, el cliente y la caja ven un cartel que no coincide con lo que se cobra.
- (b) RN-31 controla el piso de la escalera en cada escalón, pero no dice con qué costo y con qué precio se mira un grupo de precio, que tiene varios productos con costos y precios distintos.
- (c) 7.2 dice que `grupo_precio_id` solo va en PRECIO o CANTIDAD. La escalera también puede ser de todo un grupo (RF-14), y la base ya lo admite.
- (d) RF-95 no dice qué lleva la copia del celular de las ofertas que no se pueden aplicar sin sistema. Sin esa línea, la app ya instalada trataría la escalera como un combo y la mostraría a $0.
- (e) Hay preguntas que solo el Dueño puede responder (ver punto 5).

## 1. RN-25: un escalón bajo el costo apaga toda la escalera (a)

### Texto actual
> «Si queda **por debajo del costo**, deja de aplicarse sola a las unidades que se carguen desde ese momento y avisa «Sacá el cartel»; vuelve cuando el Dueño la corrige.» (y lo que propone la 0193 para el resto de RN-25)

### Texto propuesto
> «En una escalera, basta con que un escalón quede por debajo del costo para apagar toda la escalera: un solo cartel anuncia todos los escalones. La excepción es la misma que para las demás ofertas: guardada o prendida con PIN del Dueño, no se apaga sola.»

### Impacto
- Requisitos / CP: RN-25, CP-150 (se aplica también a la escalera); CP-133.
- Tareas del plan: T-NUE-158 (ya implementado: `BajoCosto` mira el escalón más barato y apaga la escalera entera).
- Código ya hecho: `ofertas/dominio/apagado.go`, tabla `oferta_apagada` (0147).

## 2. RN-31: la escalera en un grupo de precio (b)

### Texto actual
> «**Escalera:** el piso de RN-25 se controla en cada escalón. Un escalón por debajo del piso se guarda solo con el PIN del Dueño.»

### Texto propuesto
> «**Escalera:** el piso de RN-25 se controla en cada escalón. En una escalera de todo un grupo de precio, el piso se mira con el **mayor costo** y el **menor precio normal** del grupo (lado seguro para el margen). Un escalón por debajo del piso se guarda solo con el PIN del Dueño.»

### Impacto
- Requisitos / CP: RN-31, RN-25, RF-93; CP-143 (devolución, sin cambios).
- Tareas del plan: T-NUE-158 (ya implementado, `evaluarEscalera`).
- Código ya hecho: `ofertas/dominio/escalera.go`; sin cambio en `Evaluar` para los demás tipos.

## 3. 7.2: `grupo_precio_id` también en la escalera (c)

### Texto actual
> `int grupo_precio_id "NULL salvo PRECIO o CANTIDAD de todo un grupo (RF-93)"` (entidad `OFERTA`)

### Texto propuesto
> `int grupo_precio_id "NULL salvo PRECIO, CANTIDAD o ESCALERA de todo un grupo (RF-93)"`

Nota: la entidad `OFERTA_ESCALON` ya está en 7.2 (desde 2 a 3 escalones, precio por unidad). La tabla real se llama `oferta_escalon` y tiene su clave `(oferta_id, cantidad_desde)`; no hace falta cambiar el modelo, solo el nombre en la lectura.

### Impacto
- Requisitos / CP: 7.2, RF-14, RF-93.
- Tareas del plan: T-NUE-158 (migración 0148, ya aplicada sin editar).
- Código ya hecho: `backend/migrations/0148_oferta_escalera.sql` (`CHECK` de `grupo_precio_id` admite `ESCALERA`).

## 4. RF-95: la copia del celular para la escalera (d)

### Texto actual
> «Cuando el celular no tiene conexión con el local, «Vender» usa los precios y ofertas de la copia guardada (RF-24)…»

### Texto propuesto
> «…Las ofertas que no se pueden aplicar sin el sistema (hoy, la escalera) van en la copia solo con su título y su vigencia, para avisar que no rigen. No se aplican, no llevan precio y no se muestran a $0.»

### Impacto
- Requisitos / CP: RF-95, RF-24; RN-30 (el celular no crea ni edita escaleras).
- Tareas del plan: T-NUE-158 (copia en un campo aparte `no_aplican`; ficha y borradores del celular no muestran $0).
- Código ya hecho: `ofertas/adaptadores/http/copia.go`, `frontend/src/celular/lib/{copia,noAplican}.ts`.

## 5. Preguntas abiertas para el Dueño (e)

Las dos preguntas de `docs/tareas/T-NUE-158/laminas.md` son los puntos 5.1 y 5.2: no se repiten.

### 5.1 «Llevando 1: $X» en el cartel y en la lista impresa
- Texto actual: el maestro no dice qué lleva el cartel de una escalera.
- Propuesta de la lámina: el cartel de varios escalones dice «Llevando 1: $1.850» (precio normal) debajo de los escalones; la lista impresa lo repite.
- Opción recomendada (aplicada): se muestra. Alternativa: no mostrarlo, y el cartel solo tiene los escalones.
- Impacto: carteles y lista impresa, sin cambio de cálculo.

### 5.2 Aviso de RN-31 (descuento a mano) visible para el cajero
- Texto actual (RN-31): «Si un descuento a mano deja un renglón con oferta por debajo del margen mínimo, la caja lo dice antes de aplicarlo.» No dice quién lo ve.
- Propuesta aplicada: lo ve el cajero, con el nombre del producto y el texto «queda por debajo del margen mínimo», sin costo ni margen (RN-21). Un cajero que prueba importes podría deducir el costo.
- Opción recomendada (aplicada): se muestra al cajero y no frena el cobro. Alternativa: mostrarlo solo al Dueño, o sacar la palabra «margen mínimo» del texto.
- Impacto: ajuste de caja (`ModalAjuste`, `pos/servicio/ajustes.go`); RN-21 y RN-31.

### 5.3 «Borrador» y «Cómo le fue» en una oferta sin guardar
- Texto actual (RF-14 y la ficha de ofertas): ningún tipo de oferta muestra «Borrador» ni «Cómo le fue» en una oferta todavía sin guardar; una prueba (`e2e/combos.spec.ts`) exige que un borrador no tenga «Cómo le fue».
- Propuesta de las láminas de la escalera: mostrar «Borrador» con su ícono y el panel «Cómo le fue» con «Todavía no tuvo ventas.».
- Opción recomendada (aplicada): no mostrarlos en la escalera, para que todas las fichas se vean iguales. Alternativa: cambiarlo en todos los tipos a la vez, y ajustar la prueba.
- Impacto: ficha de todos los tipos de oferta (`FichaOferta`, `PanelResultado`) y la prueba e2e.

## Alternativas
- Si el Dueño prefiere otra regla en (a) o (b), solo cambia el texto del maestro; el código se ajusta con una línea en `apagado.go` o `escalera.go`.
- Para (c) y (d) no hay alternativa razonable: la base y la copia ya están hechas.
