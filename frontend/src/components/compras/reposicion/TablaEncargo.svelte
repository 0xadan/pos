<script lang="ts">
  // Lo que respondió quien compra, renglón por renglón (láminas Q-Pedido-en-el-celular y Q-Compra-terminada; RF-78).
  // Mientras compra importa el motivo; al terminar, el precio de hoy contra el último costo.
  import { ultimoBulto, type RenglonCompra } from '../../../celular/lib/compra'
  import { formatearPantalla } from '../../../lib/dinero'
  import { cambioDePrecio, motivoPC, pediste, respuestaPC, type EncargoPC } from '../../../lib/encargo'
  import Estado from '../../base/Estado.svelte'
  import Tabla from '../../base/Tabla.svelte'
  import type { ColumnaTabla } from '../../base/tabla'

  let { encargo }: { encargo: EncargoPC } = $props()

  // Sin lugar (1024 y 1366, con los dos paneles al lado) el cambio va debajo del precio, para que el producto se lea.
  let ancho = $state(0)
  const angosta = $derived(ancho > 0 && ancho < 760)
  const columnas = $derived<ColumnaTabla[]>([
    { id: 'producto', titulo: 'Producto' },
    ...(encargo.terminada ? [] : [{ id: 'motivo', titulo: 'Motivo', ancho: 100 }]),
    { id: 'pediste', titulo: 'Pediste', ancho: 62 },
    { id: 'respondio', titulo: 'Respondió', ancho: angosta ? 108 : 118 },
    { id: 'precio', titulo: 'Precio de hoy', ancho: 92, derecha: true },
    ...(encargo.terminada ? [{ id: 'ultimo', titulo: 'Último costo', ancho: 92, derecha: true }] : []),
    ...(encargo.terminada && !angosta ? [{ id: 'cambio', titulo: 'Cambio', ancho: 98, tituloOculto: true }] : []),
  ])
  const hayPacks = $derived(encargo.renglones.some((r) => r.porBulto > 1))
  const hayKilos = $derived(encargo.renglones.some((r) => r.pesable))
  // «/kg» y no «el kilo»: tiene que entrar entero en la columna.
  const plata = (centavos: number | null, r: RenglonCompra): string => (centavos === null ? '—' : `${formatearPantalla(centavos)}${r.pesable ? '/kg' : ''}`)
</script>

{#snippet cambio(r: RenglonCompra)}
  {@const x = cambioDePrecio(r, encargo.consultarDesde)}
  {#if x?.avisar}<Estado tono="atencion" texto={x.texto} />{:else if x}{x.texto}{/if}
{/snippet}

<div class="shrink-0" bind:clientWidth={ancho}>
<Tabla altoFila={44} {columnas} filas={encargo.renglones} clave={(r) => r.id} etiqueta="Lo que respondió" testid="encargo-renglones" testidFila={() => 'encargo-renglon'}>
  {#snippet celda(r, c)}
    {#if c.id === 'producto'}
      <span class="block truncate" title={r.nombre}>{r.nombre}</span>
      {#if r.respuesta?.reemplazo}<span class="block truncate text-detalle text-tinta-suave">Llevó {r.respuesta.reemplazo.nombre}</span>{/if}
    {:else if c.id === 'motivo'}
      {@const m = motivoPC(r.motivo)}
      {#if m}<Estado tono={m.tono} texto={m.texto} icono={m.icono} />{:else}<span class="text-tinta-suave">—</span>{/if}
    {:else if c.id === 'pediste'}
      <span class="block leading-tight whitespace-normal">{pediste(r)}</span>
    {:else if c.id === 'respondio'}
      {@const x = respuestaPC(r)}
      {#if x}<Estado tono={x.tono} texto={x.texto} />{:else}<span class="text-tinta-suave">Sin responder</span>{/if}
    {:else if c.id === 'precio'}
      {#if r.respuesta}{plata(r.respuesta.precioBulto, r)}{/if}
      {#if encargo.terminada && angosta}<span class="flex justify-end text-detalle font-normal">{@render cambio(r)}</span>{/if}
    {:else if c.id === 'ultimo'}
      {plata(ultimoBulto(r), r)}
    {:else}
      {@render cambio(r)}
    {/if}
  {/snippet}
</Tabla>
</div>
<p class="m-0 text-detalle text-tinta-suave">{!hayPacks ? '' : hayKilos ? 'Los precios son por pack; por kilo donde dice «/kg». ' : 'Los precios son por pack. '}Los costos cambian recién cuando guardás la compra.</p>
