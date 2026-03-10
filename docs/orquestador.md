# 🚀 PaaS Core: Documentación de Infraestructura (Docker Swarm + Go)

Esta documentación detalla el funcionamiento del motor de orquestación y la API de gestión construida en **Go**. El sistema permite gestionar un cluster distribuido de servidores con balanceo de carga automático.

---

## 🏗️ Arquitectura del Sistema

El PaaS opera bajo un modelo de **Malla de Enrutamiento Dinámica**. El sistema se divide en tres capas:

### 1. Capa de Control (API en Go)
Es el "Cerebro" del sistema. Utiliza el SDK de Docker (Moby) para manipular el estado del cluster.
* **Seguridad:** Autenticación mediante JWT y encriptación de credenciales.
* **Gestión de Estado:** Comunicación directa con el socket de Docker para orquestar nodos y servicios.

### 2. Capa de Red (Overlay Network)
Se ha implementado una red virtual llamada `paas-public`.
* **Driver:** `overlay`.
* **Función:** Crea una red privada entre todos los servidores físicos. Los contenedores en diferentes nodos se comunican como si estuvieran en el mismo switch.
* **Scope:** Swarm (Multihost).



### 3. Capa de Tráfico (Ingress Proxy)
Utiliza **Traefik** como Ingress Controller, desplegado en modo `Global`.
* **Modo Global:** Se despliega exactamente una instancia en cada nodo del cluster.
* **Auto-configuración:** Traefik escucha el socket de Docker y crea rutas en tiempo real basadas en etiquetas (*Labels*).

---

## 🖥️ Gestión de Nodos (Node Management)

### Roles de Nodo
| Rol | Función |
| :--- | :--- |
| **Manager** | Orquestación, gestión de la base de datos distribuida (Raft) y control de la API. |
| **Worker** | Nodo de ejecución puro. Ejecuta contenedores pero no tiene autoridad de gestión. |

### Estados de Disponibilidad
| Estado | Descripción | Acción del Sistema |
| :--- | :--- | :--- |
| **Active** | Operativo. | El nodo es elegible para recibir nuevas aplicaciones. |
| **Pause** | En espera. | Mantiene sus apps actuales pero no acepta nuevas tareas. |
| **Drain** | Mantenimiento. | **Evacúa** inmediatamente todas las apps hacia otros nodos activos. |



---

## 🛠️ Endpoints de la API Implementados

### Gestión de Nodos
* `GET /api/v1/nodes`: Lista el inventario de servidores, roles y salud actual.
* `POST /api/v1/nodes/:id/role?action=promote|demote`: Cambia la jerarquía del nodo (Worker ↔ Manager).
* `POST /api/v1/nodes/:id/availability?status=active|drain|pause`: Controla el ciclo de vida del nodo.

### Orquestación de Base
* `POST /api/v1/swarm/init-proxy`: Ejecuta el "bootstrap" del cluster:
    1. Crea la red `paas-public`.
    2. Despliega el servicio `paas-proxy` (Traefik) en todo el cluster.

---

## 🔄 Funcionamiento del "Self-Healing"

El sistema implementa un **Bucle de Reconciliación**:
1. **Detección:** Si un nodo cae o entra en modo `Drain`, el Manager detecta que el estado real difiere del deseado.
2. **Reprogramación:** El orquestador busca nodos con estado `Active` y capacidad disponible.
3. **Migración:** Las tareas se relanzan automáticamente en nodos sanos.
4. **Actualización de Tráfico:** El Ingress Proxy (Traefik) detecta la nueva ubicación de la app y actualiza el balanceo de carga sin intervención manual.



---

## 📋 Roadmap de Desarrollo
- [ ] **Deployment Engine:** Creación de servicios con límites de recursos (CPU/RAM).
- [ ] **Volume Persistence:** Gestión de datos persistentes en arquitecturas multi-nodo.
- [ ] **Observabilidad:** Streaming de logs de contenedores y métricas de consumo por nodo.