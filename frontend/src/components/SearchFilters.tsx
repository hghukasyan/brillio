import type { FormEvent } from "react";
import type { SearchForm } from "../types";

type Props = {
  draft: SearchForm;
  loading: boolean;
  onChange: <K extends keyof SearchForm>(key: K, value: SearchForm[K]) => void;
  onSubmit: () => void;
  onReset: () => void;
};

export function SearchFilters({ draft, loading, onChange, onSubmit, onReset }: Props) {
  function handleSubmit(e: FormEvent) {
    e.preventDefault();
    onSubmit();
  }

  return (
    <form className="filters" onSubmit={handleSubmit} aria-label="Listing search filters">
      <label htmlFor="targetBudget">
        Target budget (desired price) *
        <input
          id="targetBudget"
          name="targetBudget"
          type="number"
          min={Number.MIN_VALUE}
          step="any"
          inputMode="decimal"
          required
          value={draft.targetBudget}
          onChange={(e) => onChange("targetBudget", e.target.value)}
        />
      </label>
      <label htmlFor="minPrice">
        Min price
        <input
          id="minPrice"
          name="minPrice"
          type="number"
          min={0}
          step="any"
          inputMode="decimal"
          value={draft.minPrice}
          onChange={(e) => onChange("minPrice", e.target.value)}
        />
      </label>
      <label htmlFor="maxPrice">
        Max price
        <input
          id="maxPrice"
          name="maxPrice"
          type="number"
          min={0}
          step="any"
          inputMode="decimal"
          value={draft.maxPrice}
          onChange={(e) => onChange("maxPrice", e.target.value)}
        />
      </label>
      <label htmlFor="minBedrooms">
        Min bedrooms
        <input
          id="minBedrooms"
          name="minBedrooms"
          type="number"
          min={0}
          step={1}
          inputMode="numeric"
          value={draft.minBedrooms}
          onChange={(e) => onChange("minBedrooms", e.target.value)}
        />
      </label>
      <label htmlFor="city">
        City
        <input
          id="city"
          name="city"
          type="text"
          maxLength={100}
          autoComplete="address-level2"
          placeholder="e.g. Springfield"
          value={draft.city}
          onChange={(e) => onChange("city", e.target.value)}
        />
      </label>
      <label htmlFor="keyword">
        Keyword
        <input
          id="keyword"
          name="keyword"
          type="text"
          maxLength={100}
          placeholder="Matches description"
          value={draft.keyword}
          onChange={(e) => onChange("keyword", e.target.value)}
        />
      </label>
      <label htmlFor="pageSize">
        Page size
        <input
          id="pageSize"
          name="pageSize"
          type="number"
          min={1}
          max={100}
          step={1}
          inputMode="numeric"
          value={draft.pageSize}
          onChange={(e) => onChange("pageSize", e.target.value)}
        />
      </label>
      <div className="filter-actions">
        <button type="submit" disabled={loading}>
          {loading ? "Searching…" : "Search"}
        </button>
        <button type="button" className="secondary" disabled={loading} onClick={onReset}>
          Reset
        </button>
      </div>
    </form>
  );
}
