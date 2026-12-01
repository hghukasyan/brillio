type Props = {
  page: number;
  totalPages: number;
  loading: boolean;
  onPrev: () => void;
  onNext: () => void;
};

export function Pagination({ page, totalPages, loading, onPrev, onNext }: Props) {
  return (
    <div className="pager" role="navigation" aria-label="Results pages">
      <button type="button" disabled={loading || page <= 1} onClick={onPrev}>
        Previous
      </button>
      <span className="page-indicator">
        Page {page} of {Math.max(totalPages, 1)}
      </span>
      <button type="button" disabled={loading || page >= totalPages} onClick={onNext}>
        Next
      </button>
    </div>
  );
}
