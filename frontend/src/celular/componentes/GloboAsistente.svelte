<script lang="ts">
  // Una respuesta del asistente (láminas 04b y 04j): el texto, los números que usó y lo que dejó armado.
  import { trozosConNegrita } from '../../lib/asistente'
  import type { MensajeVista } from '../../lib/asistenteVista'
  import { datosEnGlobo, tarjetaDe, textoUsados } from '../lib/asistenteCelular'
  import Icono from './Icono.svelte'

  let { mensaje, simple, verDatos }: { mensaje: MensajeVista; simple: boolean; verDatos: () => void } = $props()

  const datos = $derived(datosEnGlobo(mensaje.pasos))
  // De una boleta leída no hay más datos que la compra que ya se ve.
  const soloBoleta = $derived(mensaje.borradores.length > 0 && mensaje.pasos.every((p) => p.herramienta === 'cargar_boleta'))
</script>

<div class="globo ia" data-testid="asistente-respuesta">
  {#if mensaje.texto !== ''}
    <p class="dicho">{#each trozosConNegrita(mensaje.texto) as t, i (i)}{#if t.negrita}<b>{t.texto}</b>{:else}{t.texto}{/if}{/each}</p>
  {/if}
  {#each datos as [a, b], i (i)}<div class="dato"><span>{a}</span><b>{b}</b></div>{/each}
  {#each mensaje.borradores as b (b.pasoId)}
    {@const t = tarjetaDe(b, simple)}
    <div class="caja-aviso info"><b><Icono nombre="lapiz" />{t.titulo}</b>{t.texto ?? ''}</div>
    {#if t.boton}<a class="btn borde ancho" href={t.boton.ruta}>{t.boton.texto}</a>{/if}
  {/each}
  {#if mensaje.pasos.length > 0 && !soloBoleta}
    <button type="button" class="btn texto usados" onclick={verDatos}><Icono nombre="lista" />{textoUsados(mensaje.pasos)}</button>
  {/if}
</div>
