import { useQuery } from '@tanstack/react-query'
import { call, connected, type PlanReading, type Recommendation, type WorkloadQuery } from './api'

/**
 * What to change, and what queries cost, over the last days.
 *
 * Server only: a fixture of plausible advice is advice nobody should follow.
 * Not refetched on focus, because an audit reads every plan the organization
 * has and the answer moves by the hour, not by the click.
 */
export function useRecommendations(days: number) {
  const live = connected()
  const query = useQuery({
    queryKey: ['performance', 'recommendations', days],
    queryFn: () => listRecommendations(days),
    enabled: live,
    refetchOnWindowFocus: false,
    staleTime: 60_000,
    retry: 1,
  })
  return { ...query, live }
}

export function useWorkload(days: number) {
  const live = connected()
  const query = useQuery({
    queryKey: ['performance', 'queries', days],
    queryFn: () => listWorkload(days),
    enabled: live,
    refetchOnWindowFocus: false,
    staleTime: 60_000,
    retry: 1,
  })
  return { ...query, live }
}

/** The latest plan read for one statement, where one project's source ran it. */
export function usePlans(fingerprint: string | undefined, project: string, source: string) {
  return useQuery({
    queryKey: ['performance', 'plans', fingerprint, project, source],
    queryFn: () => readPlans(fingerprint ?? '', project, source),
    enabled: connected() && !!fingerprint,
    refetchOnWindowFocus: false,
    staleTime: 60_000,
    retry: 1,
  })
}

function performanceQuery(days: number, project?: string): string {
  const q = new URLSearchParams({ days: String(days) })
  if (project) q.set('project', project)
  return q.toString()
}

function listWorkload(days: number, project?: string) {
  return call<{ days: number; queries: WorkloadQuery[] }>(
    `/v1/org/performance/queries?${performanceQuery(days, project)}`)
}

function listRecommendations(days: number, project?: string) {
  return call<{ days: number; recommendations: Recommendation[] }>(
    `/v1/org/performance/recommendations?${performanceQuery(days, project)}`)
}

function readPlans(fingerprint: string, project: string, source: string) {
  const q = new URLSearchParams({ project, source })
  return call<{ plans: PlanReading[] }>(
    `/v1/org/performance/plans/${encodeURIComponent(fingerprint)}?${q}`)
}
