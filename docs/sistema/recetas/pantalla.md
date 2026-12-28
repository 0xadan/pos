# Receta: agregar una pantalla

Para sumar una pantalla de Gestión (todo lo que no es la caja). Para una ventana encima de la caja, la guía es
[Teclado y lector](../frontend/teclado-y-lector.md#sumar-una-ventana-a-la-caja); para sumar algo a una pantalla que ya
existe, alcanza con el documento de su zona.

## Antes de empezar

- **La lámina.** Ninguna pantalla se programa sin su dibujo aprobado en `docs/diseno/desde-cero/`. Si no está, se
  dibuja y se aprueba primero (skill `.agents/skills/diseno-pantallas/SKILL.md`).
- [La pantalla](../frontend.md), [Gestión: lo común](../frontend/gestion-comun.md) y
  [Piezas base](../frontend/piezas-base.md). La regla es `.claude/rules/pantalla.md`.
- **¿Tiene que ser una pantalla?** Muchas veces alcanza con una pestaña: los lotes de tarjeta son una pestaña de
  Cobros, con su propia dirección, y no figuran en el menú.
- **¿La ve el Cajero?** ¿Y las rutas que usa, también?

## Pasos

Las rutas cortas cuelgan de `frontend/src/`.

1. **Lo que le pide al servidor**, con la receta [Ruta de la API](ruta.md). El cliente, en `lib/<tema>Api.ts`.
2. **Las cuentas y los textos**, en un archivo de `lib/` sin nada de pantalla, con su prueba. Lo que está adentro de
   un `.svelte` es mucho más difícil de probar.
3. **La lista de pantallas**, en `lib/gestion.ts`:
   - `PANTALLAS_GESTION`, siempre.
   - `NAV_GESTION`, si va en el menú; si es una pestaña de otra, `seccionNav`, para que el menú marque a la madre, y
     el componente que dibuja las pestañas, como `components/marco/PestanasCobros.svelte`.
   - `VEDADAS_AL_CAJERO`, si es solo del Dueño.
   - `hashAlVolver`, si `Esc` tiene que volver a otro lado.
4. **La vista**, en `views/`. Arranca con `EncabezadoPantalla` y usa las piezas de `components/base/`. Las partes, en
   `components/<zona>/`.
5. **`App.svelte`**: su renglón en `VISTAS_GESTION`. Cada pantalla se baja aparte.
6. **Los tres estados que no son el normal**: cargando, vacía y con error. Las piezas ya existen.
7. **Si se puede perder algo escrito**, `anotarSinGuardar`
   ([cambios sin guardar](../frontend/gestion-comun.md#cambios-sin-guardar)).
8. **Playwright**: una spec propia y su renglón en `frontend/e2e/auditoria-pantallas.spec.ts`, que recorre todas
   buscando errores, textos rotos y cosas que no entran.

## Ejemplo para imitar

«Lotes de tarjeta»: `views/LotesTarjeta.svelte`, `components/cobros/FichaLote.svelte`, `lib/lotesTarjeta.ts` con su
prueba, `stores/lotesTarjeta.svelte.ts` y `frontend/e2e/lotes-tarjeta.spec.ts`. Los commits son `42f9e7b6` y
`85d172fc`. Es una lista a la izquierda y una ficha a la derecha, la forma que más se repite.

## Lo que piden las pruebas

Se agregó una pantalla de prueba solo en `PANTALLAS_GESTION` y en `NAV_GESTION`:

| Falla | Qué pide |
| :--- | :--- |
| `svelte-check`, en `App.svelte` | La vista en `VISTAS_GESTION` |
| `stores/ruta.pantallas.test.ts` | Sumarla a sus listas `GESTION` y, si corresponde, `VEDADAS` |
| `lib/gestion.test.ts` | El orden del menú |
| `lib/gestion.cajero.test.ts` | Qué ve el Cajero |
| `components/gestion/gestion.test.ts` | El menú dibujado, con todos sus textos |

Ninguna de ellas pide la spec ni el renglón de la auditoría.

## Qué se olvida siempre

- **Esconderla no la protege.** Lo que impide que un Cajero vea esos datos es el permiso de la ruta, en el servidor.
- **Mientras no se sabe quién opera**, el rol es `null`. Tratalo como Cajero, o se ven por un instante botones que no
  van.
- **Volver a leer cuando corresponde.** Al volver la conexión, y después de guardar. Si el dato también está en un
  aviso del menú o en otra pantalla, hay que avisarle: la lista está en
  [Cuándo se vuelve a leer](../frontend/gestion-comun.md#cuándo-se-vuelve-a-leer).
- **Una respuesta vieja puede llegar después de la nueva.** `lib/vigencia.ts` lo resuelve.
- **La dirección se arma con `hrefGestion`**, no escrita a mano.
- **La medida de la lámina va en `rem`**, no en píxeles. La PC del local tiene 1920×1080, pero tiene que entrar en
  1366×768.
- **Todo se puede hacer con el mouse**, y también con `Tab` y `Enter`.
- **Colores y tamaños con el nombre del token.** `frontend/diseno/consistencia.test.ts` lo controla.
- **Un `style="…"` fijo en el HTML no anda**: lo bloquea la política de seguridad de la página.

## Cómo comprobarlo

`make test-frontend`, y después las specs que toca:

```bash
make test-e2e SPEC="e2e/<la nueva>.spec.ts"
make test-e2e SPEC="e2e/auditoria-pantallas.spec.ts"
```

Con `make capturas-diseno` y `make lienzo` se la compara con la lámina, lado a lado; para que saque la nueva hay que
sumarla a `frontend/diseno/capturas.spec.ts`. Al final, sumala a la tabla «Pantalla → documento» de
[frontend.md](../frontend.md) y al archivo de su zona.
