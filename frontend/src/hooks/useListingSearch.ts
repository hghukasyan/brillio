import { useCallback, useMemo, useRef, useState } from "react";
import { ApiError, searchListings } from "../api";
import { initialForm, type SearchForm, type SearchResponse } from "../types";

export type SearchStatus =
  | "idle"
  | "loading"
  | "success"
  | "empty"
  | "out_of_range"
  | "error";

type Attempt = { filters: SearchForm; page: number };

function formsEqual(a: SearchForm, b: SearchForm): boolean {
  return (
    a.targetBudget === b.targetBudget &&
    a.minPrice === b.minPrice &&
    a.maxPrice === b.maxPrice &&
    a.minBedrooms === b.minBedrooms &&
    a.city === b.city &&
    a.keyword === b.keyword &&
    a.pageSize === b.pageSize
  );
}

export function useListingSearch() {
  const [draft, setDraft] = useState<SearchForm>(initialForm);
  const [applied, setApplied] = useState<SearchForm | null>(null);
  const [page, setPage] = useState(1);
  const [data, setData] = useState<SearchResponse | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const requestId = useRef(0);
  const abortRef = useRef<AbortController | null>(null);
  const lastAttempt = useRef<Attempt | null>(null);

  const dirty = applied !== null && !formsEqual(draft, applied);

  const status: SearchStatus = useMemo(() => {
    if (loading) return "loading";
    if (error) return "error";
    if (!applied || !data) return "idle";
    if (data.totalResults === 0) return "empty";
    if (data.results.length === 0) return "out_of_range";
    return "success";
  }, [loading, error, applied, data]);

  const run = useCallback(async (filters: SearchForm, nextPage: number) => {
    abortRef.current?.abort();
    const controller = new AbortController();
    abortRef.current = controller;
    const id = ++requestId.current;
    lastAttempt.current = { filters, page: nextPage };

    setLoading(true);
    setError(null);
    try {
      const response = await searchListings(filters, nextPage, controller.signal);
      if (id !== requestId.current) return;
      setApplied(filters);
      setData(response);
      setPage(nextPage);
    } catch (err) {
      if (controller.signal.aborted || id !== requestId.current) return;
      setData(null);
      setError(err instanceof ApiError || err instanceof Error ? err.message : "Unexpected error");
    } finally {
      if (id === requestId.current) setLoading(false);
    }
  }, []);

  const submit = useCallback(() => run({ ...draft }, 1), [draft, run]);

  const goToPage = useCallback(
    (nextPage: number) => {
      if (!applied) return;
      void run(applied, nextPage);
    },
    [applied, run],
  );

  const retry = useCallback(() => {
    const attempt = lastAttempt.current;
    if (!attempt) {
      return run({ ...draft }, 1);
    }
    return run(attempt.filters, attempt.page);
  }, [draft, run]);

  const reset = useCallback(() => {
    abortRef.current?.abort();
    requestId.current += 1;
    lastAttempt.current = null;
    setDraft(initialForm);
    setApplied(null);
    setPage(1);
    setData(null);
    setError(null);
    setLoading(false);
  }, []);

  const updateDraft = useCallback(<K extends keyof SearchForm>(key: K, value: SearchForm[K]) => {
    setDraft((current) => ({ ...current, [key]: value }));
  }, []);

  return {
    draft,
    applied,
    dirty,
    page,
    data,
    error,
    loading,
    status,
    updateDraft,
    submit,
    goToPage,
    retry,
    reset,
  };
}
