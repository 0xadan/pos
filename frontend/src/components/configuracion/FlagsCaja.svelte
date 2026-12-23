<script lang="ts">
  // «Más usados» y «Búsqueda y lector» (lámina H-Caja-y-teclas), a la derecha de las teclas. Mismo guardado con PIN de
  // siempre (RN-21): el «Guardar» de la sección junta las teclas con esto. Apagar «Más usados» todavía no tiene backend
  // (BACKEND-PENDIENTE, «Fidelidad al lienzo»).
  import { untrack } from 'svelte'
  import type { Configuracion } from '../../lib/configuracionApi'
  import { MENSAJE_DIAS_MAS_VENDIDOS, parsearDiasMasVendidos } from '../../lib/configuracionVista'
  import { MENSAJE_NO_DISPONIBLE } from '../../lib/gestionPanelesApi'
  import Aviso from '../base/Aviso.svelte'
  import Campo from '../base/Campo.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import Panel from '../base/Panel.svelte'
  import type { GuardarSeccion, ParteGuardado } from './comun'
  import AjusteLlave from './AjusteLlave.svelte'
  import AvisoReinicio from './AvisoReinicio.svelte'
  import Resultado from './Resultado.svelte'

  // `guardar` ya no se usa: el botón de la sección guarda todo con un solo PIN (T-DIS-19).
  let { flags }: { flags: Configuracion['flags']; guardar?: GuardarSeccion } = $props()

  const editables = $derived(new Set(flags.catalogo.filter((f) => f.editable).map((f) => f.clave)))

  function inicial() {
    const v = flags.valores
    const mas = v.mas_usados as { cantidad: number; dias: number }
    const busq = (v.busqueda ?? { tolerante: true, dias_mas_vendidos: 30 }) as { tolerante: boolean; dias_mas_vendidos: number }
    return {
      agrupar_escaneos: v.agrupar_escaneos as boolean,
      cantidad: String(mas.cantidad),
      dias: String(mas.dias),
      busqueda_tolerante: busq.tolerante,
      busqueda_dias: String(busq.dias_mas_vendidos),
    }
  }

  let b = $state(untrack(inicial))
  let base = $state(untrack(inicial))
  let estado = $state('')
  let error = $state('')
  let sinBackend = $state(false)
  // T-PC5-11 (RF-87): el error de rango va bajo su campo.
  let errorBusqueda = $state('')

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

  /** Valida y devuelve las claves a guardar (el botón de la sección las guarda junto con los atajos). */
  export function preparar(): ParteGuardado | 'invalido' {
    estado = ''
    error = ''
    errorBusqueda = ''
    const diasBusqueda = editables.has('busqueda') ? parsearDiasMasVendidos(b.busqueda_dias) : null
    if (editables.has('busqueda') && diasBusqueda === null) {
      errorBusqueda = MENSAJE_DIAS_MAS_VENDIDOS
      return 'invalido'
    }
    return {
      nombre: 'flags',
      cambios: {
        agrupar_escaneos: b.agrupar_escaneos,
        mas_usados: { cantidad: Number(b.cantidad), dias: Number(b.dias) },
        ...(diasBusqueda !== null ? { busqueda: { tolerante: b.busqueda_tolerante, dias_mas_vendidos: diasBusqueda } } : {}),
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
        prendida={true}
        onCambiar={() => (sinBackend = true)}
        testid="flag-mas_usados_activo"
      />
      {#if sinBackend}<Aviso tipo="atencion" titulo={MENSAJE_NO_DISPONIBLE} onCerrar={() => (sinBackend = false)} />{/if}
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
</section>
