import { keepPreviousData, useInfiniteQuery, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api, type LeadPatch, type LeadQuery } from "./api/client";
import { useToast } from "./ui";

export const useStats = () => useQuery({ queryKey: ["stats"], queryFn: api.stats });
export const useForms = () => useQuery({ queryKey: ["forms"], queryFn: api.forms });
export const useMe = () => useQuery({ queryKey: ["me"], queryFn: api.me, staleTime: Infinity });
export const useLead = (id: number) => useQuery({ queryKey: ["lead", id], queryFn: () => api.lead(id) });

export function useLeads(query: LeadQuery) {
  return useInfiniteQuery({
    queryKey: ["leads", query],
    queryFn: ({ pageParam }) => api.leads(query, pageParam),
    initialPageParam: "",
    getNextPageParam: (page) => page.next_cursor || undefined,
    // Hold the old rows while a filter changes, so the page does not jump.
    placeholderData: keepPreviousData,
  });
}

export const useEvents = (id: number) =>
  useInfiniteQuery({
    queryKey: ["events", id],
    queryFn: ({ pageParam }) => api.events(id, pageParam),
    initialPageParam: "",
    getNextPageParam: (page) => page.next_cursor || undefined,
  });

/** Refetches everything that a changed lead can affect. */
export function useRefreshLeads() {
  const client = useQueryClient();
  return (keys = ["leads", "lead", "events", "stats"]) =>
    Promise.all(keys.map((key) => client.invalidateQueries({ queryKey: [key] })));
}

export function useUpdateLead() {
  const refresh = useRefreshLeads();
  const toast = useToast();
  return useMutation({
    mutationFn: ({ id, patch }: { id: number; patch: LeadPatch; done?: string }) => api.updateLead(id, patch),
    onSuccess: (_, { done }) => done && toast(done),
    onError: (e) => toast(e.message, "error"),
    onSettled: () => refresh(),
  });
}
