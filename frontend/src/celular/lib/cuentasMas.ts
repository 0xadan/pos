// Lo que cuentan los renglones de «Más»: cuántos hay, nunca plata. Lo que no contesta no se muestra.
import type { Api } from '../../lib/api'
import { crearClienteClientesApi } from '../../lib/clientesApi'
import { crearClienteSalud } from '../../lib/saludApi'
import type { Rol } from './apiCelular'
import { separarAvisos } from './avisosVistos'
import { listaClientes } from './clientesCelular'
import { cargarCobros, cobrosDe } from './cobrosCelular'

export interface CuentasMas {
  deben?: number
  aRevisar?: number
  sinVer?: number
}

export async function cargarCuentasMas(api: Api, rol: Rol, almacen: Pick<Storage, 'getItem' | 'setItem' | 'removeItem'>): Promise<CuentasMas> {
  const si = <T>(p: Promise<T>): Promise<T | undefined> => p.catch(() => undefined)
  const [deben, aRevisar, sinVer] = await Promise.all([
    si(crearClienteClientesApi(api).listar().then((c) => listaClientes(c, 'deben').length)),
    si(cargarCobros(api).then((c) => cobrosDe(c, 'revisar').length)),
    rol === 'DUENO' ? si(crearClienteSalud(api).avisos().then((a) => separarAvisos(a, almacen).sinVer.length)) : undefined,
  ])
  return { deben, aRevisar, sinVer }
}
