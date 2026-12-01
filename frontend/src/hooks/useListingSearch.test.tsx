import { act, renderHook, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { useListingSearch } from "./useListingSearch";

const sample = {
  results: [
    {
      id: "A1",
      source: "MLS_A",
      address: "123 Main",
      city: "Springfield",
      state: "VA",
      zip: "22150",
      price: 450000,
      bedrooms: 2,
      bathrooms: 1.5,
      sqft: 980,
      listedDate: "2026-08-29",
      status: "active",
      description: "Bright",
      relevanceScore: 0.9,
    },
  ],
  page: 1,
  pageSize: 5,
  totalResults: 6,
  totalPages: 2,
};

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe("useListingSearch", () => {
  it("paginates with applied filters even when draft city was edited", async () => {
    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input);
      if (url.includes("page=2") && url.includes("city=Springfield")) {
        return new Response(JSON.stringify({ ...sample, page: 2 }), { status: 200 });
      }
      if (url.includes("city=Springfield")) {
        return new Response(JSON.stringify(sample), { status: 200 });
      }
      if (url.includes("city=Fairfax")) {
        return new Response(
          JSON.stringify({ ...sample, results: [], totalResults: 0, totalPages: 0 }),
          { status: 200 },
        );
      }
      return new Response(JSON.stringify(sample), { status: 200 });
    });
    vi.stubGlobal("fetch", fetchMock);

    const { result } = renderHook(() => useListingSearch());

    await act(async () => {
      result.current.updateDraft("city", "Springfield");
    });
    await act(async () => {
      await result.current.submit();
    });
    await waitFor(() => expect(result.current.status).toBe("success"));

    await act(async () => {
      result.current.updateDraft("city", "Fairfax");
    });
    await act(async () => {
      result.current.goToPage(2);
    });

    await waitFor(() => expect(result.current.page).toBe(2));
    expect(result.current.data?.page).toBe(2);
    expect(result.current.dirty).toBe(true);
    const urls = fetchMock.mock.calls.map((c) => String(c[0]));
    expect(urls.some((u) => u.includes("page=2") && u.includes("city=Springfield"))).toBe(true);
    expect(urls.some((u) => u.includes("page=2") && u.includes("city=Fairfax"))).toBe(false);
  });

  it("retry repeats failed pagination with original filters and page", async () => {
    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input);
      if (url.includes("page=2")) {
        if (fetchMock.mock.calls.filter((c) => String(c[0]).includes("page=2")).length === 1) {
          return new Response(JSON.stringify({ detail: "boom" }), { status: 500 });
        }
        return new Response(JSON.stringify({ ...sample, page: 2 }), { status: 200 });
      }
      return new Response(JSON.stringify(sample), { status: 200 });
    });
    vi.stubGlobal("fetch", fetchMock);

    const { result } = renderHook(() => useListingSearch());
    await act(async () => {
      result.current.updateDraft("city", "Springfield");
    });
    await act(async () => {
      await result.current.submit();
    });
    await waitFor(() => expect(result.current.status).toBe("success"));

    await act(async () => {
      await result.current.goToPage(2);
    });
    await waitFor(() => expect(result.current.status).toBe("error"));

    await act(async () => {
      await result.current.retry();
    });
    await waitFor(() => expect(result.current.status).toBe("success"));
    const lastUrl = String(fetchMock.mock.calls.at(-1)?.[0]);
    expect(lastUrl).toContain("page=2");
    expect(lastUrl).toContain("city=Springfield");
    expect(result.current.page).toBe(2);
  });

  it("reset aborts in-flight search and ignores the stale completion", async () => {
    let resolve!: (v: Response) => void;
    const pending = new Promise<Response>((r) => {
      resolve = r;
    });
    vi.stubGlobal(
      "fetch",
      vi.fn(() => pending),
    );
    const { result } = renderHook(() => useListingSearch());
    let inFlight!: Promise<void>;
    await act(async () => {
      inFlight = result.current.submit();
    });
    await waitFor(() => expect(result.current.loading).toBe(true));
    await act(async () => {
      result.current.reset();
    });
    expect(result.current.loading).toBe(false);
    expect(result.current.status).toBe("idle");
    expect(result.current.data).toBeNull();
    expect(result.current.applied).toBeNull();

    resolve(new Response(JSON.stringify(sample), { status: 200 }));
    await act(async () => {
      await inFlight;
    });
    expect(result.current.status).toBe("idle");
    expect(result.current.data).toBeNull();
    expect(result.current.applied).toBeNull();
    expect(result.current.loading).toBe(false);
  });

  it("maps zero totalResults to empty status", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () =>
        new Response(
          JSON.stringify({ results: [], page: 1, pageSize: 5, totalResults: 0, totalPages: 0 }),
          { status: 200 },
        ),
      ),
    );
    const { result } = renderHook(() => useListingSearch());
    await act(async () => {
      await result.current.submit();
    });
    await waitFor(() => expect(result.current.status).toBe("empty"));
  });

  it("ignores stale slower response after a newer search", async () => {
    let resolveFirst!: (v: Response) => void;
    const first = new Promise<Response>((r) => {
      resolveFirst = r;
    });
    const fetchMock = vi
      .fn()
      .mockImplementationOnce(() => first)
      .mockImplementationOnce(async () => new Response(JSON.stringify(sample), { status: 200 }));
    vi.stubGlobal("fetch", fetchMock);

    const { result } = renderHook(() => useListingSearch());
    let firstSubmit!: Promise<void>;
    await act(async () => {
      firstSubmit = result.current.submit();
    });
    await act(async () => {
      result.current.updateDraft("city", "Reston");
    });
    await act(async () => {
      await result.current.submit();
    });
    resolveFirst(
      new Response(
        JSON.stringify({ ...sample, results: [], totalResults: 0, totalPages: 0 }),
        { status: 200 },
      ),
    );
    await act(async () => {
      await firstSubmit;
    });
    await waitFor(() => expect(result.current.status).toBe("success"));
    expect(result.current.data?.totalResults).toBe(6);
  });
});
