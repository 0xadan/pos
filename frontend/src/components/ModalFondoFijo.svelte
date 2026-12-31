<script lang="ts">
  // Apertura del turno con el efectivo inicial (lámina Z-Abrir-turno; RF-20; de $0 a $100.000.000). Las teclas (Enter,
  // Esc, Alt+V) las maneja la caja con teclado/caja.ts; acá las letras van al campo (RN-15, modo Modal). Atajos
  // $10.000 / $20.000 / $30.000. El campo no pierde el foco: la ✕ y los botones no lo toman y, si se toca otra parte,
  // vuelve. El último cierre sale de GET /api/caja/ultimo-cierre (no exige turno).
  import { onMount } from 'svelte'
  import { crearClienteCaja } from '../lib/cajaApi'
  import { formatearPantalla, parsearCentavos } from '../lib/dinero'
  import { textoDiferenciaLienzo } from '../lib/cierre'
  import { ATAJOS_FONDO, entradaDeCentavos, textoUltimoCierre } from '../lib/modalesDinero'
  import { entradaDesdeTexto, formatearEntrada } from '../lib/montoEntrada'
  import { crearGuardaRafaga } from '../lib/rafaga'
  import { elegirConFlecha } from '../teclado/flechas'
  import { esDeRafaga } from '../teclado/lectorDom'
  import { api } from '../stores/sesion.svelte'
  import { operador } from '../stores/operador.svelte'
  import Boton from './base/Boton.svelte'
  import Campo from './base/Campo.svelte'
  import Ventana from './base/Ventana.svelte'

  let {
    texto = $bindable(''),
    error,
    enviando,
    onConfirmar,
    onCancelar,
    onEditar,
  }: {
    /** Entrada canónica de montoEntrada («20000», «1250,5»): la que entiende validarFondo. */
    texto: string
    error: string | null
    enviando: boolean
    onConfirmar: () => void
    onCancelar: () => void
    onEditar: () => void
  } = $props()

  const caja = crearClienteCaja(api)
  let campo: HTMLInputElement | undefined = $state()
  let dialogo: HTMLDivElement | undefined = $state()
  let ultimoCierre = $state<{ cuando: string; quedo: string; diferencia: string | null } | null>(null)

  // Igual que validarFondo: «20000,» todavía no se entiende.
  const centavos = $derived(parsearCentavos(texto))
  const atajo = $derived(ATAJOS_FONDO.find((a) => a.centavos === centavos)?.id ?? null)

  onMount(() => {
    void caja
      .ultimoCierre()
      .then((c) => {
        if (c === null) return
        const frase = textoUltimoCierre(c.cierre, new Date())
        // «El último turno cerró ayer a las 21:10.» → «ayer 21:10».
        if (frase === null) return
        const cuando = frase.replace('El último turno cerró ', '').replace(' a las ', ' ').replace(/\.$/, '')
        ultimoCierre = {
          cuando: c.cerradoPor === '' ? cuando : `${cuando} · ${c.cerradoPor}`,
          // Lo contado al cerrar.
          quedo: formatearPantalla(c.contadoEfectivoCentavos),
          diferencia: c.diferenciaCentavos === null ? null : textoDiferenciaLienzo(c.diferenciaCentavos),
        }
      })
      .catch(() => {
        // Sin el dato no se muestra la línea: abrir el turno no depende de esto.
      })
  })

  // Al montar y cada vez que termina un intento (error nuevo o fin de la espera), el foco vuelve al campo.
  $effect(() => {
    void error
    void enviando
    campo?.focus()
  })

  function devolverFoco(): void {
    queueMicrotask(() => {
      if (campo?.isConnected && document.activeElement !== campo) campo.focus()
    })
  }

  function alEnfocar(ev: FocusEvent): void {
    if (ev.target !== campo) devolverFoco()
  }

  function alDesenfocar(ev: FocusEvent): void {
    const destino = ev.relatedTarget
    if (destino === null || (destino instanceof Node && dialogo?.contains(destino))) devolverFoco()
  }

  // RN-15: una ráfaga del lector en el campo se deshace (como Movimiento).
  const guarda = crearGuardaRafaga<{ texto: string }>({
    capturar: () => ({ texto }),
    aplicar: (p) => {
      texto = p.texto
    },
    esDeRafaga,
  })

  function alEscribir(ev: Event): void {
    const c = ev.currentTarget as HTMLInputElement
    const e = entradaDesdeTexto(c.value)
    if (!guarda.restaurarSi(ev, (p) => e === entradaDesdeTexto(p.texto))) {
      texto = e
      aMano = e !== ''
      onEditar()
    }
    c.value = formatearEntrada(texto).replace('$', '')
  }

  function elegirAtajo(id: string): void {
    const a = ATAJOS_FONDO.find((x) => x.id === id)
    if (enviando || a === undefined) return
    texto = entradaDeCentavos(a.centavos)
    aMano = false
    onEditar()
  }
  /** «Ana · Cajero»; sin repetir cuando el nombre es el rol («Dueño»). */
  const quien = $derived.by(() => {
    const o = operador.operador
    if (!o) return ''
    const rol = o.rol === 'DUENO' ? 'Dueño' : 'Cajero'
    return o.nombre === rol ? rol : `${o.nombre} · ${rol}`
  })

  let filaAtajos = $state<HTMLDivElement>()
  /** Hay un importe escrito a mano (o que ya venía cargado): una flecha no lo pisa. */
  let aMano = false
  onMount(() => {
    aMano = texto !== ''
  })
</script>

<!-- ← → eligen el importe rápido; el cursor sigue en «Efectivo inicial». -->
<svelte:window onkeydown={(ev) => { if (!aMano) elegirConFlecha(ev, filaAtajos) }} />

<Ventana
  titulo="Abrir turno"
  tituloSufijo={quien}
  onCerrar={onCancelar}
  bind:dialogo
  idTitulo="titulo-fondo-fijo"
  testid="modal-fondo-fijo"
  cerrarDeshabilitado={enviando}
  onfocusin={alEnfocar}
  onfocusout={alDesenfocar}
  onkeydown={(ev) => guarda.alTeclear(ev)}
>
  <Campo
    rotulo="Efectivo inicial"
    unidad="$"
    inputmode="decimal"
    data-foco-inicial
    importe
    value={formatearEntrada(texto).replace('$', '')}
    oninput={alEscribir}
    bind:elemento={campo}
    error={error}
  />
  <div bind:this={filaAtajos} class="flex shrink-0 gap-1.5">
    {#each ATAJOS_FONDO as a (a.id)}
      <Boton class="flex-1" sinFoco disabled={enviando} aria-pressed={atajo === a.id} data-testid="fondo-atajo-{a.id}" onclick={() => elegirAtajo(a.id)}>{a.nombre}</Boton>
    {/each}
  </div>
  {#if ultimoCierre}
    <div class="shrink-0 rounded-control border border-linea text-control" data-testid="fondo-ultimo-cierre">
      <div class="flex min-h-7.5 items-center gap-2 border-b border-linea-renglon px-2.5">
        <span class="flex-1">Último cierre</span><b>{ultimoCierre.cuando}</b>
      </div>
      <div class="flex min-h-7.5 items-center gap-2 border-b border-linea-renglon px-2.5 last:border-b-0">
        <span class="flex-1">Quedó en el cajón</span><b>{ultimoCierre.quedo}</b>
      </div>
      {#if ultimoCierre.diferencia !== null}
        <div class="flex min-h-7.5 items-center gap-2 px-2.5">
          <span class="flex-1">Diferencia de ese cierre</span><b>{ultimoCierre.diferencia}</b>
        </div>
      {/if}
    </div>
  {/if}

  {#snippet pie()}
    <Boton sinFoco disabled={enviando} onclick={onCancelar}>Volver</Boton>
    <Boton variante="principal" icono="listo" sinFoco data-testid="fondo-confirmar" ocupado={enviando} onclick={onConfirmar}>Abrir turno</Boton>
  {/snippet}
</Ventana>
