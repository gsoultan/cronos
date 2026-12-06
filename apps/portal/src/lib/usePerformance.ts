import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { call, connected, type AppliedFix, type PlanReading, type Recommendation, type ReportSpeed, type WorkloadQuery } from './api'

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

/**
 * The fixes made lately, with their before and after. Read again every few
 * seconds while one is running, because an index finishing is the moment
 * somebody is waiting for.
 */
export function useApplied() {
  return useQuery({
    queryKey: ['performance', 'applied'],
    queryFn: () => call<{ applied: AppliedFix[] }>('/v1/org/performance/applied'),
    enabled: connected(),
    refetchOnWindowFocus: false,
    refetchInterval: (q) => (q.state.data?.applied.some((a) => a.status === 'running') ? 5_000 : false),
    retry: 1,
  })
}

/** Makes a fix, by Cronos or by hand, and reads the page again after. */
export function useApply() {
  const client = useQueryClient()
  return useMutation({
    mutationFn: ({ id, how }: { id: string; how: 'cronos' | 'hand' }) =>
      call<AppliedFix>(`/v1/org/performance/recommendations/${encodeURIComponent(id)}/apply`, {
        method: 'POST', body: JSON.stringify({ how }),
      }),
    onSuccess: () => void client.invalidateQueries({ queryKey: ['performance'] }),
  })
}

/**
 * How long a report takes to open in the current project, for those who may
 * read its performance. Off for everybody else, who would only be told no.
 */
export function useReportSpeed(report: string, allowed: boolean, days = 7) {
  return useQuery({
    queryKey: ['performance', 'speed', report, days],
    queryFn: () => call<ReportSpeed>(
      `/v1/org/performance/reports/${encodeURIComponent(report)}/speed?days=${days}`),
    enabled: connected() && allowed,
    refetchOnWindowFocus: false,
    staleTime: 60_000,
    retry: false,
  })
}

/** A recommendation in plain words, from the deployment's model. */
export function useAdvise() {
  return useMutation({
    mutationFn: (id: string) => call<{ text: string }>(
      `/v1/org/performance/recommendations/${encodeURIComponent(id)}/explain`, { method: 'POST' }),
  })
}
