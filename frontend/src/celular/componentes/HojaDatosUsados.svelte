<script lang="ts">
  // Lámina 04j «Datos usados»: cada consulta con su período y todo lo que devolvió. Una fila ancha va en un renglón.
  import type { PasoAsistente } from '../../lib/asistente'
  import { datosUsados } from '../lib/asistenteCelular'
  import Hoja from './Hoja.svelte'
  import Icono from './Icono.svelte'

  let { pasos, cerrar }: { pasos: PasoAsistente[]; cerrar: () => void } = $props()
</script>

<Hoja titulo="Datos usados" {cerrar}>
  {#each datosUsados(pasos) as c, i (i)}
    <h3 class="rotulo usado">{c.titulo}</h3>
    {#if c.motivo}<p class="fallo"><Icono nombre="error" />{c.motivo}</p>{/if}
    {#each c.grupos as g, j (j)}
      {#if g.titulo !== ''}<p class="nota">{g.titulo}</p>{/if}
      {#if g.tabla.columnas.length <= 2}
        <div class="panel datos">
          {#each g.tabla.filas as f, k (k)}<div class="dato"><span>{f[0]}</span><b>{f[1] ?? ''}</b></div>{/each}
        </div>
      {:else}
        <div class="panel">
          {#each g.tabla.filas as f, k (k)}
            <div class="renglon largo">
              <span class="t"><b>{f[0]}</b><small>{f.slice(1).map((v, n) => `${g.tabla.columnas[n + 1].titulo}: ${v}`).join(' · ')}</small></span>
            </div>
          {/each}
        </div>
      {/if}
    {/each}
    {#if c.motivo === null && c.grupos.length === 0}<p class="nota">No hay datos en ese período.</p>{/if}
    {#if c.recortado}<p class="nota">Hay más datos: la lista está cortada.</p>{/if}
  {/each}
</Hoja>
