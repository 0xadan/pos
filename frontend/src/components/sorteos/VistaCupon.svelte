<script lang="ts">
  // «Así sale el cupón» (láminas P-Cupon-sorteo-*): el papel de 80 mm a escala. Las medidas son las de la lámina de
  // 576 px, en cqw del ancho del papel; el QR es de muestra.
  import type { VistaCuponDatos } from '../../lib/sorteosCupon'
  import { matrizQR } from '../../lib/qr'

  let { cupon }: { cupon: VistaCuponDatos } = $props()

  /** px de la lámina (papel de 576) → ancho relativo. */
  const px = (n: number): string => `${(n / 576) * 100}cqw`

  const qr = $derived.by(() => {
    if (cupon.qr === null) return null
    try {
      const m = matrizQR(cupon.qr)
      return { lado: m.length, camino: m.flatMap((fila, y) => fila.map((negro, x) => (negro ? `M${x} ${y}h1v1h-1z` : ''))).join('') }
    } catch {
      return null
    }
  })
  // Con el nombre en dos renglones el papel se achica para entrar entero.
  const ancho = $derived(cupon.nombre.length > 1 ? 'max-w-52' : 'max-w-57.5')
</script>

{#snippet raya()}<div class="w-full bg-tinta" style:height={px(4)} style:margin="{px(18)} 0"></div>{/snippet}

<div class="flex shrink-0 justify-center rounded-control border border-linea bg-fondo p-3" data-testid="sorteo-vista-cupon">
  <div class="@container w-full {ancho}">
    <div class="flex flex-col items-center bg-superficie text-center leading-tight text-tinta" style:padding={px(20)}>
      {#if cupon.reimpresion}
        <div class="w-full bg-tinta font-black text-superficie" style:font-size={px(26)} style:padding="{px(6)} 0">REIMPRESIÓN</div>
      {/if}
      <div class="font-extrabold" style:font-size={px(26)}>{cupon.comercio}</div>
      {#each cupon.nombre as renglon, i (i)}
        <div class="max-w-full break-words font-black" style:font-size={px(44)}>{renglon}</div>
      {/each}
      <div class="font-bold" style:font-size={px(26)} style:margin-top={px(6)}>{cupon.sortea}</div>
      {@render raya()}
      <div class="font-extrabold" style:font-size={px(22)}>PREMIO</div>
      {#each cupon.premio as p, i (i)}
        <div class="max-w-full break-words font-medium" style:font-size={px(26)}>{p}</div>
      {/each}
      {@render raya()}
      <div class="font-extrabold" style:font-size={px(22)}>{cupon.tituloNumeros}</div>
      {#each cupon.numeros as fila, i (i)}
        <div class="num flex justify-center font-black leading-[1.1] tracking-[-0.05em]" style:font-size={px(fila.some((n) => n.length > 4) ? 56 : 64)} style:gap={px(32)}>
          {#each fila as n (n)}<span>{n}</span>{/each}
        </div>
      {/each}
      <div class="font-semibold" style:font-size={px(22)} style:margin-top={px(4)}>{cupon.origen}</div>
      {@render raya()}
      {#if qr !== null}
        <div class="relative flex justify-center">
          <svg viewBox="0 0 {qr.lado} {qr.lado}" style:width={px(264)} style:height={px(264)} class="fill-tinta" aria-hidden="true"><path d={qr.camino} /></svg>
          <span class="absolute top-1/2 -translate-y-1/2 border-2 border-tinta bg-superficie px-1 font-extrabold whitespace-nowrap" style:font-size={px(22)}>QR DE MUESTRA</span>
        </div>
        <div class="font-bold" style:font-size={px(26)} style:margin-top={px(10)}>
          {#each cupon.grupo as g (g)}<div>{g}</div>{/each}
        </div>
        {@render raya()}
      {/if}
      {#each cupon.retiro as r (r)}<div class="font-medium" style:font-size={px(26)}>{r}</div>{/each}
      <div class="font-black" style:font-size={px(26)} style:margin-top={px(12)}>{cupon.legal}</div>
    </div>
  </div>
</div>
