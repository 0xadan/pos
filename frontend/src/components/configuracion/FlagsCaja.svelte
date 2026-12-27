<script lang="ts">
  // «Más usados», «Búsqueda y lector» (lámina H-Caja-y-teclas) y «Aviso de retiro» (RF-20), a la derecha de las teclas. Los
  // guarda el «Guardar» de la sección (RN-21, propuesta 0149).
  import { untrack } from 'svelte'
  import type { Configuracion } from '../../lib/configuracionApi'
  import { MENSAJE_DIAS_MAS_VENDIDOS, parsearDiasMasVendidos } from '../../lib/configuracionVista'
  import { MAX_IMPORTE_CENTAVOS, centavosAEntrada, formatearPantalla, parsearCentavos } from '../../lib/dinero'
  import { entradaDesdeTexto, formatearEntrada, sinComaFinal } from '../../lib/montoEntrada'
  import Campo from '../base/Campo.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import Panel from '../base/Panel.svelte'
  import { mensajeDe, type GuardarSeccion } from './comun'
  import AjusteLlave from './AjusteLlave.svelte'
  import GuardarPanel from './GuardarPanel.svelte'

  let { flags, guardar, duenoVerificado = false }: { flags: Configuracion['flags']; guardar: GuardarSeccion; duenoVerificado?: boolean } = $props()

  const editables = $derived(new Set(flags.catalogo.filter((f) => f.editable).map((f) => f.clave)))

  // RF-20: el servidor manda el monto solo al Dueño verificado; si deja de serlo se tapa ya, sin esperar la relectura.
  const RETIRO = 'efectivo_aviso_retiro_centavos'
  const veRetiro = $derived(duenoVerificado && editables.has(RETIRO))
  const retiroGuardado = $derived(typeof flags.valores[RETIRO] === 'number' ? centavosAEntrada(flags.valores[RETIRO]) : '')

  function inicial() {
    const v = flags.valores
    const mas = v.mas_usados as { cantidad: number; dias: number }
    const busq = (v.busqueda ?? { tolerante: true, dias_mas_vendidos: 30 }) as { tolerante: boolean; dias_mas_vendidos: number }
    return {
      agrupar_escaneos: v.agrupar_escaneos as boolean,
      mas_activo: v.mas_usados_activo !== false,
      cantidad: String(mas.cantidad),
      dias: String(mas.dias),
      busqueda_tolerante: busq.tolerante,
      busqueda_dias: String(busq.dias_mas_vendidos),
      retiro: retiroGuardado,
    }
  }

  let b = $state(untrack(inicial))
  let base = $state(untrack(inicial))
  // T-PC5-11 (RF-87): el error de rango va bajo su campo.
  let errorBusqueda = $state('')
  let errorRetiro = $state('')

  // El monto aparece, cambia o se va al releer con otro operador; lo que el Dueño estaba escribiendo se conserva.
  $effect(() => {
    const guardado = retiroGuardado
    untrack(() => {
      if (guardado === '' || b.retiro === base.retiro) b.retiro = guardado
      base.retiro = guardado
    })
  })

  // Lo guardado se suma a las opciones para no perder un valor raro.
  const opciones = (base_: number[], actual: string, texto: (n: number) => string): { id: string; nombre: string }[] =>
    [...new Set([...base_, Number(actual)])]
      .filter(Number.isFinite)
      .sort((x, y) => x - y)
      .map((n) => ({ id: String(n), nombre: texto(n) }))
  const cuantos = $derived(opciones([8, 12, 16, 24], b.cantidad, (n) => `${n} productos`))
  const periodos = $derived(opciones([7, 15, 30, 90], b.dias, (n) => `Los últimos ${n} días`))

  type PanelCaja = 'mas' | 'busqueda' | 'retiro'
  const CLAVES = { mas: ['mas_activo', 'cantidad', 'dias'], busqueda: ['agrupar_escaneos', 'busqueda_tolerante', 'busqueda_dias'], retiro: ['retiro'] } as const
  const cambio = (p: PanelCaja): boolean => CLAVES[p].some((k) => b[k] !== base[k])
  /** Lo que pasó al guardar se dice en su panel. */
  let ultimo = $state<{ panel: PanelCaja; estado: string; error: string } | null>(null)
  const resultado = (p: PanelCaja) => ({ estado: ultimo?.panel === p ? ultimo.estado : '', error: ultimo?.panel === p ? ultimo.error : '' })

  /** Guarda lo de un panel; lo que se esté cambiando en los demás no se toca. */
  async function guardarPanel(panel: PanelCaja, valores: Record<string, unknown>): Promise<void> {
    ultimo = null
    try {
      const estado = await guardar('flags', valores)
      ultimo = { panel, estado, error: '' }
      if (estado === '') return
      const guardado = inicial()
      const propias = Object.fromEntries(CLAVES[panel].map((k) => [k, guardado[k]]))
      Object.assign(b, propias)
      Object.assign(base, propias)
    } catch (e) {
      ultimo = { panel, estado: '', error: mensajeDe(e) }
    }
  }

  const guardarMasUsados = (): Promise<void> =>
    guardarPanel('mas', {
      ...(editables.has('mas_usados_activo') ? { mas_usados_activo: b.mas_activo } : {}),
      mas_usados: { cantidad: Number(b.cantidad), dias: Number(b.dias) },
    })

  async function guardarBusqueda(): Promise<void> {
    ultimo = null
    errorBusqueda = ''
    const dias = editables.has('busqueda') ? parsearDiasMasVendidos(b.busqueda_dias) : null
    if (editables.has('busqueda') && dias === null) {
      errorBusqueda = MENSAJE_DIAS_MAS_VENDIDOS
      document.getElementById('flag-busqueda-dias')?.focus()
      return
    }
    await guardarPanel('busqueda', {
      ...(editables.has('agrupar_escaneos') ? { agrupar_escaneos: b.agrupar_escaneos } : {}),
      ...(dias !== null ? { busqueda: { tolerante: b.busqueda_tolerante, dias_mas_vendidos: dias } } : {}),
    })
  }

  async function guardarRetiro(): Promise<void> {
    ultimo = null
    errorRetiro = ''
    // Vacío es lo mismo que 0: sin aviso.
    const retiro = parsearCentavos(sinComaFinal(b.retiro) || '0')
    if (retiro === null) {
      errorRetiro = `El máximo es ${formatearPantalla(MAX_IMPORTE_CENTAVOS)}.`
      document.getElementById('flag-aviso-retiro')?.focus()
      return
    }
    await guardarPanel('retiro', { [RETIRO]: retiro })
  }
</script>

<section aria-label="Lector y búsqueda" class="flex shrink-0 flex-col gap-3" data-testid="flags-caja">
  {#if editables.has('mas_usados')}
    <Panel titulo="Más usados" class="shrink-0" testid="flag-mas_usados">
      <AjusteLlave
        titulo="Mostrar los más usados en la caja"
        detalle="Botones con los productos que más se venden sin código."
        prendida={b.mas_activo}
        onCambiar={(v) => (b.mas_activo = v)}
        deshabilitado={!editables.has('mas_usados_activo')}
        testid="flag-mas_usados_activo"
      />
      <div class="flex items-end gap-2">
        <ListaElegir class="flex-1" rotulo="Cuántos" data-testid="flag-mas-cantidad" data-clave="mas_usados" bind:value={b.cantidad} opciones={cuantos} />
        <ListaElegir class="flex-1" rotulo="Mirando las ventas de" data-testid="flag-mas-dias" data-clave="mas_usados" bind:value={b.dias} opciones={periodos} />
      </div>
      <p class="m-0 text-detalle text-tinta-suave">Cambian al abrir el próximo turno.</p>
      <GuardarPanel inactivo={!cambio('mas')} {...resultado('mas')} guardar={() => guardarMasUsados()} />
    </Panel>
  {/if}
  {#if editables.has('agrupar_escaneos') || editables.has('busqueda')}
    <Panel titulo="Búsqueda y lector" class="shrink-0">
      {#if editables.has('agrupar_escaneos')}
        <AjusteLlave
          titulo="Juntar escaneos repetidos"
          detalle="Dos veces el mismo código suma cantidad en un solo renglón."
          prendida={b.agrupar_escaneos}
          onCambiar={(v) => (b.agrupar_escaneos = v)}
          testid="flag-agrupar_escaneos"
        />
      {/if}
      {#if editables.has('busqueda')}
        <AjusteLlave
          titulo="Búsqueda tolerante"
          detalle="Encuentra aunque haya un error de tipeo y usa los sinónimos."
          prendida={b.busqueda_tolerante}
          onCambiar={(v) => (b.busqueda_tolerante = v)}
          testid="flag-busqueda"
        />
        <div data-testid="flag-busqueda_dias">
          <Campo
            class="w-47.5"
            rotulo="Ordenar por lo más vendido en"
            unidad="días"
            id="flag-busqueda-dias"
            inputmode="numeric"
            data-clave="busqueda"
            value={b.busqueda_dias}
            error={errorBusqueda || null}
            oninput={(ev) => {
              b.busqueda_dias = ev.currentTarget.value
              errorBusqueda = ''
            }}
          />
        </div>
      {/if}
      <GuardarPanel inactivo={!cambio('busqueda')} {...resultado('busqueda')} guardar={() => guardarBusqueda()} />
    </Panel>
  {/if}
  {#if veRetiro}
    <Panel titulo="Aviso de retiro" class="shrink-0" testid="flag-efectivo_aviso_retiro_centavos">
      <Campo
        class="w-62.5"
        rotulo="Avisarme cuando en el cajón haya"
        unidad="$"
        id="flag-aviso-retiro"
        inputmode="decimal"
        importe
        data-clave={RETIRO}
        value={formatearEntrada(b.retiro).replace('$', '')}
        error={errorRetiro || null}
        oninput={(ev) => {
          b.retiro = entradaDesdeTexto(ev.currentTarget.value)
          ev.currentTarget.value = formatearEntrada(b.retiro).replace('$', '')
          errorRetiro = ''
        }}
      />
      <p class="m-0 text-detalle text-tinta-suave">0 = no avisar. Cuenta también el fondo fijo.</p>
      <GuardarPanel inactivo={!cambio('retiro')} {...resultado('retiro')} guardar={() => guardarRetiro()} />
    </Panel>
  {/if}
</section>
