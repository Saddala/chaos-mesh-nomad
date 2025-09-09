/*
 * Nomad API helpers
 */
import http from './http'

export interface NomadJob {
  ID: string
  Name: string
}

export interface NomadNode {
  ID: string
  Name: string
}

export const fetchNomadJobs = () => http.get<NomadJob[]>('/nomad/jobs')
export const fetchNomadNodes = () => http.get<NomadNode[]>('/nomad/nodes')
