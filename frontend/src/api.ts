import type { RankedListing, SearchForm, SearchResponse } from "./types";

const API_BASE = import.meta.env.VITE_API_BASE ?? "";

export class ApiError extends Error {
  status: number;
  field?: string;

  constructor(status: number, message: string, field?: string) {
    super(message);
    this.status = status;
    this.field = field;
  }
}

function optionalNumber(value: string, field: string): number | undefined {
  const trimmed = value.trim();
  if (!trimmed) return undefined;
  const n = Number(trimmed);
  if (!Number.isFinite(n)) throw new Error(`${field} must be a finite number`);
  return n;
}

export function validateForm(form: SearchForm): void {
  const budget = Number(form.targetBudget);
  if (!form.targetBudget.trim() || !Number.isFinite(budget) || budget <= 0) {
    throw new Error("targetBudget must be a finite number greater than 0");
  }
  const pageSize = Number(form.pageSize || "10");
  if (!Number.isInteger(pageSize) || pageSize < 1 || pageSize > 100) {
    throw new Error("pageSize must be an integer between 1 and 100");
  }
  const minPrice = optionalNumber(form.minPrice, "minPrice");
  const maxPrice = optionalNumber(form.maxPrice, "maxPrice");
  if (minPrice !== undefined && minPrice < 0) throw new Error("minPrice must be >= 0");
  if (maxPrice !== undefined && maxPrice < 0) throw new Error("maxPrice must be >= 0");
  if (minPrice !== undefined && maxPrice !== undefined && minPrice > maxPrice) {
    throw new Error("minPrice cannot be greater than maxPrice");
  }
  const beds = optionalNumber(form.minBedrooms, "minBedrooms");
  if (beds !== undefined && (!Number.isInteger(beds) || beds < 0 || !Number.isSafeInteger(beds))) {
    throw new Error("minBedrooms must be a safe non-negative integer");
  }
  if (form.city.length > 100) throw new Error("city exceeds maximum length");
  if (form.keyword.length > 100) throw new Error("keyword exceeds maximum length");
}

function buildQuery(form: SearchForm, page: number): URLSearchParams {
  validateForm(form);
  const budget = Number(form.targetBudget);
  const pageSize = Number(form.pageSize || "10");
  const params = new URLSearchParams({
    targetBudget: String(budget),
    page: String(page),
    pageSize: String(pageSize),
  });
  const minPrice = optionalNumber(form.minPrice, "minPrice");
  const maxPrice = optionalNumber(form.maxPrice, "maxPrice");
  const minBedrooms = optionalNumber(form.minBedrooms, "minBedrooms");
  if (minPrice !== undefined) params.set("minPrice", String(minPrice));
  if (maxPrice !== undefined) params.set("maxPrice", String(maxPrice));
  if (minBedrooms !== undefined) params.set("minBedrooms", String(minBedrooms));
  if (form.city.trim()) params.set("city", form.city.trim());
  if (form.keyword.trim()) params.set("keyword", form.keyword.trim());
  return params;
}

function isListing(v: unknown): v is RankedListing {
  if (!v || typeof v !== "object") return false;
  const o = v as Record<string, unknown>;
  return (
    typeof o.id === "string" &&
    typeof o.source === "string" &&
    typeof o.address === "string" &&
    typeof o.price === "number" &&
    typeof o.bedrooms === "number" &&
    typeof o.bathrooms === "number" &&
    typeof o.sqft === "number" &&
    typeof o.listedDate === "string" &&
    typeof o.relevanceScore === "number"
  );
}

function parseSearchResponse(body: unknown): SearchResponse {
  if (!body || typeof body !== "object") {
    throw new Error("Malformed API response");
  }
  const o = body as Record<string, unknown>;
  if (!Array.isArray(o.results) || !o.results.every(isListing)) {
    throw new Error("Malformed API response: results");
  }
  for (const key of ["page", "pageSize", "totalResults", "totalPages"] as const) {
    if (typeof o[key] !== "number") {
      throw new Error(`Malformed API response: ${key}`);
    }
  }
  return body as SearchResponse;
}

export async function searchListings(
  form: SearchForm,
  page: number,
  signal?: AbortSignal,
): Promise<SearchResponse> {
  const params = buildQuery(form, page);
  const response = await fetch(`${API_BASE}/api/listings/search?${params}`, { signal });
  const body: unknown = await response.json().catch(() => null);

  if (!response.ok) {
    const rec = body && typeof body === "object" ? (body as Record<string, unknown>) : null;
    const detail = typeof rec?.detail === "string" ? rec.detail : `Request failed (${response.status})`;
    const field = typeof rec?.field === "string" ? rec.field : undefined;
    throw new ApiError(response.status, detail, field);
  }
  return parseSearchResponse(body);
}
