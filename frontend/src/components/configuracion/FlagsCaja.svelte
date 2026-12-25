<script lang="ts">
  // «Más usados», «Búsqueda y lector» (lámina H-Caja-y-teclas) y «Aviso de retiro» (RF-20), a la derecha de las teclas. Mismo guardado con PIN de
  // siempre (RN-21): el «Guardar» de la sección junta las teclas con esto.
  import { tick, untrack } from 'svelte'
  import type { Configuracion } from '../../lib/configuracionApi'
  import { MENSAJE_DIAS_MAS_VENDIDOS, parsearDiasMasVendidos } from '../../lib/configuracionVista'
  import { MAX_IMPORTE_CENTAVOS, centavosAEntrada, formatearPantalla, parsearCentavos } from '../../lib/dinero'
  import { entradaDesdeTexto, formatearEntrada, sinComaFinal } from '../../lib/montoEntrada'
  import Campo from '../base/Campo.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import Panel from '../base/Panel.svelte'
  import type { GuardarSeccion, ParteGuardado } from './comun'
  import AjusteLlave from './AjusteLlave.svelte'
  import AvisoReinicio from './AvisoReinicio.svelte'
  import Resultado from './Resultado.svelte'

  // `guardar` ya no se usa: el botón de la sección guarda todo con un solo PIN (T-DIS-19).
  let { flags, duenoVerificado = false }: { flags: Configuracion['flags']; guardar?: GuardarSeccion; duenoVerificado?: boolean } = $props()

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
  let estado = $state('')
  let error = $state('')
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

  export function hayCambios(): boolean {
    return JSON.stringify(b) !== JSON.stringify(base)
  }

  /** Lleva el foco al campo con error y deja su tarjeta entera a la vista, ya con el aviso de la sección puesto arriba. */
  async function irAlCampo(id: string): Promise<void> {
    await tick()
    const campo = document.getElementById(id)
    campo?.focus({ preventScroll: true })
    campo?.closest('section')?.scrollIntoView?.({ block: 'nearest' })
  }

  /** Lo que dice el aviso de la sección cuando `preparar` dio 'invalido': nombra el dato por el título de su tarjeta. */
  export function revisar(): string {
    return errorRetiro !== '' ? 'Revisá el monto de «Aviso de retiro».' : 'Revisá los días de «Búsqueda y lector».'
  }

  /** Valida y devuelve las claves a guardar (el botón de la sección las guarda junto con los atajos). */
  export function preparar(): ParteGuardado | 'invalido' {
    estado = ''
    error = ''
    errorBusqueda = ''
    errorRetiro = ''
    const diasBusqueda = editables.has('busqueda') ? parsearDiasMasVendidos(b.busqueda_dias) : null
    if (editables.has('busqueda') && diasBusqueda === null) {
      errorBusqueda = MENSAJE_DIAS_MAS_VENDIDOS
      void irAlCampo('flag-busqueda-dias')
      return 'invalido'
    }
    // Vacío es lo mismo que 0: sin aviso.
    const retiro = veRetiro ? parsearCentavos(sinComaFinal(b.retiro) || '0') : null
    if (veRetiro && retiro === null) {
      errorRetiro = `El máximo es ${formatearPantalla(MAX_IMPORTE_CENTAVOS)}.`
      void irAlCampo('flag-aviso-retiro')
      return 'invalido'
    }
    return {
      nombre: 'flags',
      cambios: {
        agrupar_escaneos: b.agrupar_escaneos,
        ...(editables.has('mas_usados_activo') ? { mas_usados_activo: b.mas_activo } : {}),
        mas_usados: { cantidad: Number(b.cantidad), dias: Number(b.dias) },
        ...(diasBusqueda !== null ? { busqueda: { tolerante: b.busqueda_tolerante, dias_mas_vendidos: diasBusqueda } } : {}),
        ...(retiro !== null ? { [RETIRO]: retiro } : {}),
      },
    }
  }

  /** Resultado del guardado compartido: con éxito, el formulario vuelve a los valores guardados. */
  export function terminar(e: string, _err: string): void {
    estado = ''
    error = ''
    if (e !== '') {
      b = inicial()
      base = inicial()
    }
  }
</script>

<section aria-label="Lector y búsqueda" class="flex shrink-0 flex-col gap-3" data-testid="flags-caja">
  {#if flags.pendienteReinicio}<AvisoReinicio />{/if}
  <Resultado {estado} {error} />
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
      <p class="m-0 text-detalle text-tinta-suave">Se eligen solos al abrir el turno, entre lo que se vende sin código. Se aplica al reiniciar el programa.</p>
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
      <p class="m-0 text-detalle text-tinta-suave">El lector se prueba y se ajusta en Diagnóstico.</p>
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
      <p class="m-0 text-detalle text-tinta-suave">0 = no avisar. Cuenta también el fondo fijo. Solo lo ves vos, cuando entraste con tu PIN.</p>
    </Panel>
  {/if}
</section>
