import { SearchFilters } from "./components/SearchFilters";
import { SearchResults } from "./components/SearchResults";
import { SearchStatus } from "./components/SearchStatus";
import { useListingSearch } from "./hooks/useListingSearch";
import "./App.css";

export default function App() {
  const search = useListingSearch();

  return (
    <main className="page">
      <header>
        <h1>Listing Search</h1>
        <p className="lede">
          Internal MLS search — filter inventory, then rank by how close the list price is to your
          target and how recently it was listed.
        </p>
        <p className="scoring-note" title="Relevance is a relative ranking score, not a probability.">
          Ranking: 70% price fit to target budget + 30% recency (14-day half-life). Target budget is
          a <em>desired</em> price for ranking, not a maximum filter. Higher score = better match
          under this model.
        </p>
      </header>

      <SearchFilters
        draft={search.draft}
        loading={search.loading}
        onChange={search.updateDraft}
        onSubmit={search.submit}
        onReset={search.reset}
      />

      {search.applied && (
        <p className="applied-summary" aria-live="polite">
          Showing results for last search
          {search.dirty ? " (filters edited — click Search to apply)" : ""}.
          {search.applied.city.trim() ? ` City: ${search.applied.city.trim()}.` : ""}
          {search.applied.keyword.trim() ? ` Keyword: “${search.applied.keyword.trim()}”.` : ""}
          {` Target: $${Number(search.applied.targetBudget).toLocaleString("en-US")}.`}
        </p>
      )}

      <SearchStatus status={search.status} error={search.error} onRetry={search.retry} />

      {search.data && (search.status === "success" || search.status === "out_of_range") && (
        <SearchResults
          data={search.data}
          page={search.page}
          loading={search.loading}
          onPrev={() => search.goToPage(search.page - 1)}
          onNext={() => search.goToPage(search.page + 1)}
        />
      )}
    </main>
  );
}
