<script lang="ts">
  // Comisiones de una cuenta de cobro (RN-26, RN-21; dibujos Comisiones, ComisionesHistorial, ComisionesVacia,
  // ComisionesTarjeta, ComisionesError, ComisionesErrorFecha, ComisionesPin; T-PC5-06 tanda 2). Modal de 960×660:
  // a la izquierda «Vigentes | Historial», a la derecha la tarjeta «Nueva comisión». El porcentaje se convierte
  // a puntos básicos sobre el texto (lib/comisiones, sin float). Guardar pide el PIN del Dueño en el mismo POST
  // (el backend valida y audita). Una ráfaga del lector nunca llega al POST: la deshace lectorDom y suena el error.
  import Candado from './Candado.svelte'
  import { onMount, tick, untrack } from 'svelte'
  import { ErrorApi } from '../../lib/api'
  import {
    MEDIOS,
    campoDeError,
    cuotasParaEnviar,
    entradaComisionPermitida,
    filaGuardadaDe,
    fechaCorta,
    fechaHoraCorta,
    medioInicial,
    motivoPin,
    ordenarHistorial,
    ordenarVigentes,
    parsearComision,
    textoMedio,
    textoPb,
    type CampoError,
  } from '../../lib/comisiones'
  import type { ClienteComisiones, Comision, ComisionesCuenta, MedioComision } from '../../lib/comisionesApi'
  import type { CuentaCobro } from '../../lib/cuentasApi'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import Chips from '../gestion/Chips.svelte'
  import EstadoVacio from '../gestion/EstadoVacio.svelte'
  import FilaGestion from '../gestion/FilaGestion.svelte'
  import TablaGestion from '../gestion/TablaGestion.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import Segmentado from '../marco/Segmentado.svelte'
  import { mensajeDe, type PedirPin } from './comun'
  import { BOTON_PIE, recuperarFoco, teclaModal } from './foco'
  import Resultado from './Resultado.svelte'

  let {
    cuenta,
    cliente,
    pedirPin,
    onCerrar,
    aviso = '',
  }: {
    cuenta: CuentaCobro
    cliente: ClienteComisiones
    pedirPin: PedirPin
    onCerrar: () => void
    aviso?: string
  } = $props()

  type Vista = 'vigentes' | 'historial'
  const VISTAS = [
    { id: 'vigentes', nombre: 'Vigentes' },
    { id: 'historial', nombre: 'Historial' },
  ] as const

  let dialogo: HTMLDivElement | undefined = $state()
  let vista = $state<Vista>('vigentes')
  let carga = $state<'cargando' | 'ok' | 'error'>('cargando')
  let datos = $state.raw<ComisionesCuenta>({ vigentes: [], historial: [] })
  let medio = $state<MedioComision>(untrack(() => medioInicial(cuenta)))
  let cuotasTxt = $state('')
  let valorTxt = $state('')
  let desde = $state('')
  let desdeConFoco = $state(false)
  let enviando = $state(false)
  let errores = $state<Partial<Record<CampoError, string>>>({})
  let hecho = $state('')

  const vigentes = $derived(ordenarVigentes(datos.vigentes))
  const historial = $derived(ordenarHistorial(datos.historial))
  // Sin la lista cargada no se guarda: tras un error incierto, recién con el GET ok se sabe si la fila ya está (RN-26).
  const puedeGuardar = $derived(valorTxt.trim() !== '' && !enviando && carga === 'ok')

  const COL_VIGENTES = 'grid-cols-[1fr_6.875em_8.125em]'
  const COL_HISTORIAL = 'grid-cols-[1fr_5.625em_6.875em_6.5em]'

  async function pedir(): Promise<boolean> {
    try {
      datos = await cliente.listar(cuenta.id)
      carga = 'ok'
      return true
    } catch {
      return false
    }
  }

  // Alta con resultado incierto (red o 5xx sin poder mirar la lista): al cargar la lista se resuelve.
  let incierta: { idsAntes: Set<number>; nuevo: { medio: MedioComision; cuotas: number | null; comisionPb: number } } | null = null

  async function cargar(): Promise<void> {
    carga = 'cargando'
    if (!(await pedir())) {
      carga = 'error'
      return
    }
    if (incierta) {
      const ya = filaGuardadaDe(incierta.idsAntes, datos, incierta.nuevo)
      incierta = null
      if (ya) {
        errores = {}
        await quedoGuardada(ya.id, true)
      }
    }
  }

  onMount(() => {
    void cargar()
    dialogo?.querySelector<HTMLElement>('#comision-valor')?.focus()
  })

  function elegirMedio(m: MedioComision): void {
    medio = m
    errores = { ...errores, medio: undefined, cuotas: undefined }
  }

  function alCuotas(ev: Event & { currentTarget: HTMLInputElement }): void {
    const v = ev.currentTarget.value.trim()
    if (/^\d{0,2}$/.test(v)) {
      cuotasTxt = v
      errores = { ...errores, cuotas: undefined }
    }
    ev.currentTarget.value = cuotasTxt
  }

  // Lo que no pasa el filtro se rechaza entero y el campo queda como estaba (también la ráfaga que restaura lectorDom).
  function alValor(ev: Event & { currentTarget: HTMLInputElement }): void {
    const v = ev.currentTarget.value
    if (entradaComisionPermitida(v)) {
      valorTxt = v.trim()
      errores = { ...errores, comision: undefined, general: undefined }
    }
    ev.currentTarget.value = valorTxt
  }

  function ponerError(campo: CampoError, mensaje: string): void {
    errores = { ...errores, [campo]: mensaje }
  }

  // 400, 403, 404 y 409: el backend rechazó el alta sin guardar nada; reintentar no duplica.
  const RECHAZO_SEGURO = new Set([400, 403, 404, 409])

  async function quedoGuardada(idNuevo: number, yaListada = false): Promise<void> {
    cuotasTxt = ''
    valorTxt = ''
    desde = ''
    hecho = 'Comisión guardada.'
    if (!yaListada && !(await pedir())) {
      carga = 'error'
      return
    }
    // Una fecha futura no rige hoy: se ve en el historial.
    if (!datos.vigentes.some((f: Comision) => f.id === idNuevo)) vista = 'historial'
  }

  async function guardar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (!puedeGuardar) return
    hecho = ''
    errores = {}
    const c = parsearComision(valorTxt)
    if (c.tipo === 'vacio') return
    if (c.tipo === 'error') return ponerError('comision', c.mensaje)
    const q = cuotasParaEnviar(medio, cuotasTxt)
    if (q.tipo === 'error') return ponerError('cuotas', q.mensaje)
    const nuevo = { medio, cuotas: q.cuotas, comisionPb: c.pb, vigenteDesde: desde === '' ? null : desde }
    const idsAntes = new Set([...datos.vigentes, ...datos.historial].map((f) => f.id))
    let idNuevo = 0
    enviando = true
    try {
      const guardada = await pedirPin(
        async (pin) => {
          idNuevo = (await cliente.cargar(cuenta.id, nuevo, pin)).id
        },
        motivoPin(cuenta.nombre, nuevo.medio, nuevo.cuotas, nuevo.comisionPb, nuevo.vigenteDesde),
      )
      if (!guardada) return
      await quedoGuardada(idNuevo)
    } catch (e) {
      const mensaje = mensajeDe(e)
      if (e instanceof ErrorApi && RECHAZO_SEGURO.has(e.estado)) ponerError(campoDeError(mensaje), mensaje)
      else {
        // Red o 5xx: la fila puede haberse guardado. Se mira la lista antes de dejar reintentar; si no se puede
        // mirar, el guardado queda apagado hasta que «Reintentar» la cargue (nunca un POST a ciegas).
        if (!(await pedir())) {
          carga = 'error'
          incierta = { idsAntes, nuevo }
          ponerError('general', mensaje)
        } else {
          const ya = filaGuardadaDe(idsAntes, datos, nuevo)
          if (ya) await quedoGuardada(ya.id, true)
          else ponerError(campoDeError(mensaje), mensaje)
        }
      }
    } finally {
      enviando = false
      await tick()
      void recuperarFoco(dialogo)
    }
  }

  const describe = (campo: CampoError, id: string): string | undefined => (errores[campo] ? id : undefined)
</script>

{#snippet error(campo: CampoError, id: string)}
  {#if errores[campo]}
    <p {id} class="m-0 mt-[0.4286em] text-[0.875em] font-semibold text-error" role="alert" data-testid="comision-{campo}-error">✕ {errores[campo]}</p>
  {/if}
{/snippet}

<MarcoModal
  titulo="Comisiones · {cuenta.nombre}"
  onCerrar={() => (enviando ? undefined : onCerrar())}
  bind:dialogo
  tamano="h-[41.25em] max-w-[60em]"
  ariaCerrar="Cerrar"
  cerrarDeshabilitado={enviando}
  testid="comisiones"
  claseCuerpo="flex flex-col gap-[0.875em] px-[1.5em] py-[1.25em]"
  onkeydown={(ev) => teclaModal(ev, dialogo, onCerrar, enviando)}
>
  <Resultado estado={hecho} error={aviso} />
  <form id="form-comisiones" class="flex min-h-0 flex-1 items-stretch gap-[1em]" onsubmit={guardar}>
    <div class="flex min-w-0 flex-1 flex-col gap-[0.875em]">
      <Segmentado opciones={VISTAS} elegido={vista} onElegir={(v) => (vista = v)} etiqueta="Qué comisiones ver" testid="comisiones-vista" />
      {#if carga === 'error'}
        <AvisoGestion tono="error" texto="No se pudieron cargar las comisiones." testid="comisiones-carga-error">
          {#snippet accion()}
            <button type="button" class="boton-fila" onclick={() => void cargar()}>Reintentar</button>
          {/snippet}
        </AvisoGestion>
      {:else if vista === 'vigentes'}
        <TablaGestion
          columnas={COL_VIGENTES}
          compacta
          separacion="gap-[0.75em]"
          encabezados={[{ texto: 'Medio' }, { texto: 'Comisión', alinear: 'derecha' }, { texto: 'Desde', alinear: 'derecha' }]}
          etiqueta="Comisiones vigentes"
          testid="comisiones-vigentes"
          vacia={carga === 'ok' && vigentes.length === 0}
        >
          {#snippet vacio()}<EstadoVacio texto="Todavía no hay comisiones." icono="rayas" vertical />{/snippet}
          {#each vigentes as f, i (`${i}-${f.id}`)}
            <FilaGestion columnas={COL_VIGENTES} compacta testid="comision-fila">
              <span role="cell" class="celda-gestion font-semibold">{textoMedio(f.medio, f.cuotas)}</span>
              <span role="cell" class="celda-gestion text-right font-bold tabular-nums">{textoPb(f.comisionPb)}</span>
              <span role="cell" class="celda-gestion text-right tabular-nums">{fechaCorta(f.vigenteDesde)}</span>
            </FilaGestion>
          {/each}
        </TablaGestion>
      {:else}
        <TablaGestion
          columnas={COL_HISTORIAL}
          compacta
          separacion="gap-[0.75em]"
          encabezados={[{ texto: 'Medio' }, { texto: 'Comisión', alinear: 'derecha' }, { texto: 'Rige desde', alinear: 'derecha' }, { texto: 'Cargada', alinear: 'derecha' }]}
          etiqueta="Historial de comisiones"
          testid="comisiones-historial"
          vacia={carga === 'ok' && historial.length === 0}
        >
          {#snippet vacio()}<EstadoVacio texto="Todavía no hay comisiones." icono="rayas" vertical />{/snippet}
          {#each historial as f, i (`${i}-${f.id}`)}
            <FilaGestion columnas={COL_HISTORIAL} compacta testid="comision-fila">
              <span role="cell" class="celda-gestion font-semibold">{textoMedio(f.medio, f.cuotas)}</span>
              <span role="cell" class="celda-gestion text-right font-bold tabular-nums">{textoPb(f.comisionPb)}</span>
              <span role="cell" class="celda-gestion text-right tabular-nums">{fechaCorta(f.vigenteDesde)}</span>
              <span role="cell" class="celda-gestion text-right tabular-nums text-tinta-2">{fechaHoraCorta(f.createdAt)}</span>
            </FilaGestion>
          {/each}
        </TablaGestion>
      {/if}
    </div>

    <div class="flex flex-col">
      <div class="flex w-[21.25em] flex-none flex-col gap-[0.875em] rounded-[0.75em] border border-borde bg-suave p-[1em]">
        <div class="text-[1.125em] font-bold">Nueva comisión</div>
        <div>
          <span class="etiqueta-campo" id="comision-medio-etiqueta">Medio</span>
          <Chips opciones={MEDIOS} elegido={medio} onElegir={elegirMedio} etiqueta="Medio" testid="comision-medio" />
          {@render error('medio', 'comision-medio-error')}
        </div>
        <div class="grid gap-[0.875em] {medio === 'TARJETA' ? 'grid-cols-2' : ''}">
        {#if medio === 'TARJETA'}
          <div class="min-w-0">
            <label class="etiqueta-campo" for="comision-cuotas">Cuotas</label>
            <input
              id="comision-cuotas"
              class="campo-gestion h-[3.2941em] tabular-nums"
              inputmode="numeric"
              autocomplete="off"
              placeholder="1 pago"
              value={cuotasTxt}
              aria-invalid={errores.cuotas ? 'true' : undefined}
              aria-describedby={describe('cuotas', 'comision-cuotas-error')}
              oninput={alCuotas}
              data-testid="comision-cuotas"
            />
            {@render error('cuotas', 'comision-cuotas-error')}
          </div>
        {/if}
        <div class="min-w-0">
          <label class="etiqueta-campo" for="comision-valor">Comisión</label>
          <div class="relative">
            <input
              id="comision-valor"
              class="campo-gestion h-[3.2941em] pr-[2.5em] tabular-nums"
              inputmode="decimal"
              autocomplete="off"
              value={valorTxt}
              aria-invalid={errores.comision ? 'true' : undefined}
              aria-describedby={describe('comision', 'comision-comision-error')}
              oninput={alValor}
              data-testid="comision-valor"
            />
            <span class="pointer-events-none absolute top-1/2 right-[0.9412em] -translate-y-1/2 text-tinta-2" aria-hidden="true">%</span>
          </div>
          {@render error('comision', 'comision-comision-error')}
        </div>
        </div>
        <div>
          <label class="etiqueta-campo" for="comision-desde">Rige desde</label>
          <div class="relative">
            <input
              id="comision-desde"
              type="date"
              class="campo-gestion h-[3.2941em] tabular-nums"
              min="2000-01-01"
              max="2099-12-31"
              bind:value={desde}
              onfocus={() => (desdeConFoco = true)}
              onblur={() => (desdeConFoco = false)}
              oninput={() => (errores = { ...errores, fecha: undefined, general: undefined })}
              aria-invalid={errores.fecha ? 'true' : undefined}
              aria-describedby={describe('fecha', 'comision-fecha-error')}
              data-testid="comision-desde"
            />
            {#if desde === '' && !desdeConFoco}
              <span class="pointer-events-none absolute inset-y-[0.125em] left-[0.125em] flex w-[calc(100%-3.5em)] items-center rounded-[0.5em] bg-superficie px-[0.8235em] text-tinta-3" data-testid="comision-desde-hoy">Hoy</span>
            {/if}
          </div>
          {@render error('fecha', 'comision-fecha-error')}
        </div>
      </div>
      {#if errores.general}
        <p class="m-0 mt-[0.75em] text-[0.875em] font-semibold text-error" role="alert" data-testid="comisiones-error">✕ {errores.general}</p>
      {/if}
    </div>
  </form>
  {#snippet pie()}
    <button type="submit" form="form-comisiones" class={BOTON_PIE} disabled={!puedeGuardar} data-testid="comisiones-guardar" aria-label="Guardar comisión · PIN"><Candado />Guardar comisión</button>
  {/snippet}
</MarcoModal>
