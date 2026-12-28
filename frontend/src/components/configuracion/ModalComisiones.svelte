<script lang="ts">
  // Comisiones de una cuenta de cobro (RN-26, RN-21; T-PC5-06 tanda 2). Se abre desde la ficha de la cuenta («Ver
  // todas»). A la izquierda «Vigentes | Historial», a la derecha la tarjeta «Nueva comisión». El porcentaje se convierte
  // a puntos básicos sobre el texto (lib/comisiones, sin float). Guardar pide el PIN del Dueño en el mismo POST
  // (el backend valida y audita). Arriba, lo que cobra Mercado Pago si es distinto de lo cargado: «Usar desde hoy» carga
  // el promedio por el mismo camino (propuesta 0132, ADR 0127). Una ráfaga del lector nunca llega al POST: la deshace lectorDom y suena el error.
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
    textoInformada,
    textoMedio,
    textoPb,
    type CampoError,
  } from '../../lib/comisiones'
  import type { ClienteComisiones, Comision, ComisionesCuenta, ComisionInformada, DatosComisionNueva, MedioComision } from '../../lib/comisionesApi'
  import type { CuentaCobro } from '../../lib/cuentasApi'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import EstadoVacio from '../base/EstadoVacio.svelte'
  import FilaBotones from '../base/FilaBotones.svelte'
  import Tabla from '../base/Tabla.svelte'
  import type { ColumnaTabla } from '../base/tabla'
  import Ventana from '../base/Ventana.svelte'
  import { mensajeDe, type PedirPin } from './comun'
  import { recuperarFoco } from './foco'
  import { fechaDesdeTexto } from '../../lib/topeVista'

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
  const OPCIONES_MEDIO = MEDIOS.map((m) => ({ id: m.id, nombre: m.texto }))

  let dialogo: HTMLDivElement | undefined = $state()
  let vista = $state<Vista>('vigentes')
  let carga = $state<'cargando' | 'ok' | 'error'>('cargando')
  let datos = $state.raw<ComisionesCuenta>({ vigentes: [], historial: [], informadas: [] })
  let medio = $state<MedioComision>(untrack(() => medioInicial(cuenta)))
  let cuotasTxt = $state('')
  let valorTxt = $state('')
  let desde = $state('')
  let enviando = $state(false)
  let errores = $state<Partial<Record<CampoError, string>>>({})
  let hecho = $state('')
  // El rechazo de «Usar desde hoy» va arriba, al lado del botón: los campos son de «Nueva comisión».
  let errorInformada = $state('')

  const vigentes = $derived(ordenarVigentes(datos.vigentes))
  const historial = $derived(ordenarHistorial(datos.historial))
  // Con más de dos avisos la ventana crece, así entran enteros sin achicar el formulario.
  const distintas = $derived(datos.informadas.filter((i) => i.avisar))
  // Sin la lista cargada no se guarda: tras un error incierto, recién con el GET ok se sabe si la fila ya está (RN-26).
  const puedeGuardar = $derived(valorTxt.trim() !== '' && !enviando && carga === 'ok')

  const COL_VIGENTES: ColumnaTabla[] = [
    { id: 'medio', titulo: 'Medio' },
    { id: 'comision', titulo: 'Comisión', ancho: 90, derecha: true },
    { id: 'desde', titulo: 'Desde', ancho: 100, derecha: true },
  ]
  const COL_HISTORIAL: ColumnaTabla[] = [
    { id: 'medio', titulo: 'Medio' },
    { id: 'comision', titulo: 'Comisión', ancho: 76, derecha: true },
    { id: 'desde', titulo: 'Vale desde', ancho: 90, derecha: true },
    { id: 'cargada', titulo: 'Cargada', ancho: 90, derecha: true },
  ]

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
  let incierta: { idsAntes: Set<number>; nuevo: DatosComisionNueva; deInformada: boolean } | null = null

  async function cargar(): Promise<void> {
    carga = 'cargando'
    if (!(await pedir())) {
      carga = 'error'
      return
    }
    if (incierta) {
      const { idsAntes, nuevo, deInformada } = incierta
      const ya = filaGuardadaDe(idsAntes, datos, nuevo)
      incierta = null
      if (ya) {
        errorInformada = ''
        errores = {}
        await quedoGuardada(ya.id, deInformada, true)
      }
    }
  }

  onMount(() => void cargar())

  function elegirMedio(m: MedioComision): void {
    medio = m
    errores = { ...errores, medio: undefined, cuotas: undefined }
  }

  function alCuotas(ev: Event & { currentTarget: EventTarget & HTMLInputElement }): void {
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

  // `deInformada`: vino de «Usar desde hoy»; lo que haya escrito en «Nueva comisión» queda.
  async function quedoGuardada(idNuevo: number, deInformada: boolean, yaListada = false): Promise<void> {
    if (!deInformada) {
      cuotasTxt = ''
      valorTxt = ''
      desde = ''
    }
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
    errorInformada = ''
    errores = {}
    const c = parsearComision(valorTxt)
    if (c.tipo === 'vacio') return
    if (c.tipo === 'error') return ponerError('comision', c.mensaje)
    const q = cuotasParaEnviar(medio, cuotasTxt)
    if (q.tipo === 'error') return ponerError('cuotas', q.mensaje)
    // «dd/mm/aaaa» escrito, como en los topes; a la API va AAAA-MM-DD.
    const vigenteDesde = desde.trim() === '' ? null : fechaDesdeTexto(desde)
    if (desde.trim() !== '' && vigenteDesde === null) return ponerError('fecha', 'Escribí la fecha así: dd/mm/aaaa.')
    await cargarNueva({ medio, cuotas: q.cuotas, comisionPb: c.pb, vigenteDesde }, false)
  }

  async function usarInformada(i: ComisionInformada): Promise<void> {
    if (enviando || carga !== 'ok') return
    hecho = ''
    errorInformada = ''
    errores = {}
    await cargarNueva({ medio: i.medio, cuotas: i.cuotas, comisionPb: i.promedioPb, vigenteDesde: null }, true)
  }

  async function cargarNueva(nuevo: DatosComisionNueva, deInformada: boolean): Promise<void> {
    const mostrarError = (mensaje: string): void => (deInformada ? void (errorInformada = mensaje) : ponerError(campoDeError(mensaje), mensaje))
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
      await quedoGuardada(idNuevo, deInformada)
    } catch (e) {
      const mensaje = mensajeDe(e)
      if (e instanceof ErrorApi && RECHAZO_SEGURO.has(e.estado)) mostrarError(mensaje)
      else {
        // Red o 5xx: la fila puede haberse guardado. Se mira la lista antes de dejar reintentar; si no se puede
        // mirar, el guardado queda apagado hasta que «Reintentar» la cargue (nunca un POST a ciegas).
        if (!(await pedir())) {
          carga = 'error'
          incierta = { idsAntes, nuevo, deInformada }
          mostrarError(mensaje)
        } else {
          const ya = filaGuardadaDe(idsAntes, datos, nuevo)
          if (ya) await quedoGuardada(ya.id, deInformada, true)
          else mostrarError(mensaje)
        }
      }
    } finally {
      enviando = false
      await tick()
      void recuperarFoco(dialogo)
    }
  }

</script>

{#snippet celda(f: Comision, c: ColumnaTabla)}
  {#if c.id === 'medio'}{textoMedio(f.medio, f.cuotas)}
  {:else if c.id === 'comision'}<b>{textoPb(f.comisionPb)}</b>
  {:else if c.id === 'desde'}{fechaCorta(f.vigenteDesde)}
  {:else}<span class="text-tinta-suave">{fechaHoraCorta(f.createdAt)}</span>{/if}
{/snippet}

{#snippet vacio()}<EstadoVacio titulo="Todavía no hay comisiones." />{/snippet}

<Ventana titulo="Comisiones · {cuenta.nombre}" tamano="max-w-200 {distintas.length > 2 ? 'h-172' : 'h-140'}" cerrarDeshabilitado={enviando} testid="comisiones" onCerrar={onCerrar} bind:dialogo>
  {#if hecho}<Aviso tipo="listo" titulo={hecho} />{/if}
  {#if errorInformada}<Aviso tipo="error" titulo={errorInformada} rol="alert" testid="comisiones-informada-error" />{/if}
  {#if aviso}<Aviso tipo="error" titulo={aviso} rol="alert" />{/if}
  {#if distintas.length > 0}
    <div class="flex max-h-72 shrink-0 flex-col gap-2 overflow-y-auto" data-testid="comisiones-distintas">
      {#each distintas as i (`${i.medio}-${i.cuotas ?? 1}`)}
        {@const t = textoInformada(i)}
        <Aviso tipo="atencion" testid="comision-distinta">
          <b class="block">{t.titulo}</b>
          <span class="block text-tinta-suave">{t.detalle}</span>
          {#snippet acciones()}
            <Boton
              tamano="chico"
              class="shrink-0"
              disabled={enviando || carga !== 'ok'}
              data-testid="comision-usar-{i.medio}-{i.cuotas ?? 1}"
              aria-label="Usar desde hoy {textoPb(i.promedioPb)} para {textoMedio(i.medio, i.cuotas)} · PIN"
              onclick={() => void usarInformada(i)}>Usar desde hoy</Boton
            >
          {/snippet}
        </Aviso>
      {/each}
    </div>
  {/if}
  <form id="form-comisiones" class="flex min-h-0 flex-1 items-stretch gap-3" onsubmit={guardar}>
    <div class="flex min-h-0 min-w-0 flex-1 flex-col gap-2.5">
      <FilaBotones opciones={VISTAS} elegido={vista} onElegir={(v) => (vista = v)} etiqueta="Qué comisiones ver" testid="comisiones-vista" />
      {#if carga === 'error'}
        <Aviso tipo="error" titulo="No se pudieron cargar las comisiones." rol="alert" testid="comisiones-carga-error" accion={{ texto: 'Reintentar', onclick: () => void cargar() }} />
      {:else if vista === 'vigentes'}
        <Tabla columnas={COL_VIGENTES} filas={vigentes} clave={(f) => f.id} {celda} etiqueta="Comisiones vigentes" testid="comisiones-vigentes" testidFila={() => 'comision-fila'} vacio={carga === 'ok' ? vacio : undefined} />
      {:else}
        <Tabla columnas={COL_HISTORIAL} filas={historial} clave={(f) => f.id} {celda} etiqueta="Historial de comisiones" testid="comisiones-historial" testidFila={() => 'comision-fila'} vacio={carga === 'ok' ? vacio : undefined} />
      {/if}
    </div>

    <div class="flex w-80 shrink-0 flex-col gap-2.5 overflow-y-auto rounded-bloque border border-linea bg-fondo p-3">
      <h3 class="m-0 text-texto font-extrabold">Nueva comisión</h3>
      <div class="flex flex-col gap-1">
        <span class="text-minimo font-semibold text-tinta-suave">Medio</span>
        <FilaBotones opciones={OPCIONES_MEDIO} elegido={medio} onElegir={elegirMedio} etiqueta="Medio" variante="pildoras" testid="comision-medio" />
        {#if errores.medio}<p class="m-0 text-minimo font-semibold text-error" role="alert" data-testid="comision-medio-error">{errores.medio}</p>{/if}
      </div>
      {#if medio === 'TARJETA'}
        <Campo rotulo="Cuotas" id="comision-cuotas" inputmode="numeric" placeholder="1 pago" value={cuotasTxt} oninput={alCuotas} error={errores.cuotas} data-testid="comision-cuotas" />
      {/if}
      <Campo rotulo="Comisión" id="comision-valor" unidad="%" inputmode="decimal" data-foco-inicial value={valorTxt} oninput={alValor} error={errores.comision} data-testid="comision-valor" />
      <Campo
        rotulo="Vale desde"
        id="comision-desde"
        inputmode="numeric"
        maxlength={10}
        placeholder="dd/mm/aaaa"
        value={desde}
        ayuda={desde === '' ? 'Sin fecha: vale desde hoy.' : undefined}
        oninput={(ev) => {
          desde = ev.currentTarget.value
          errores = { ...errores, fecha: undefined, general: undefined }
        }}
        error={errores.fecha}
        data-testid="comision-desde"
      />
      {#if errores.general}<p class="m-0 text-minimo font-semibold text-error" role="alert" data-testid="comisiones-error">{errores.general}</p>{/if}
    </div>
  </form>
  {#snippet pie()}
    <Boton onclick={onCerrar} disabled={enviando}>Volver</Boton>
    <Boton type="submit" form="form-comisiones" variante="principal" icono="listo" disabled={!puedeGuardar} ocupado={enviando} data-testid="comisiones-guardar" aria-label="Guardar comisión · PIN">{enviando ? 'Guardando…' : 'Guardar comisión'}</Boton>
  {/snippet}
</Ventana>
