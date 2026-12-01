import type { SearchStatus as Status } from "../hooks/useListingSearch";

type Props = {
  status: Status;
  error: string | null;
  onRetry: () => void;
};

export function SearchStatus({ status, error, onRetry }: Props) {
  return (
    <div className="status-region" aria-live="polite">
      {status === "loading" && <p className="status">Loading results…</p>}
      {status === "error" && error && (
        <p className="status error" role="alert">
          {error}{" "}
          <button type="button" className="linkish" onClick={onRetry}>
            Retry
          </button>
        </p>
      )}
      {status === "empty" && <p className="status">No listings matched your filters.</p>}
      {status === "out_of_range" && (
        <p className="status">
          This page is out of range for the current result set. Use Previous or run a new search.
        </p>
      )}
    </div>
  );
}
