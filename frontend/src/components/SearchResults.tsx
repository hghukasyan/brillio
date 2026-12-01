import type { SearchResponse } from "../types";
import { Pagination } from "./Pagination";

type Props = {
  data: SearchResponse;
  page: number;
  loading: boolean;
  onPrev: () => void;
  onNext: () => void;
};

const money = (n: number) =>
  n.toLocaleString("en-US", {
    style: "currency",
    currency: "USD",
    maximumFractionDigits: 0,
  });

function rangeLabel(data: SearchResponse): string {
  if (data.totalResults === 0) return "0 listings";
  if (data.results.length === 0) {
    return `Page ${data.page} of ${data.totalPages} · ${data.totalResults} listings (page empty)`;
  }
  const start = (data.page - 1) * data.pageSize + 1;
  const end = start + data.results.length - 1;
  return `Showing ${start}–${end} of ${data.totalResults} listings`;
}

export function SearchResults({ data, page, loading, onPrev, onNext }: Props) {
  return (
    <section aria-label="Search results">
      <p className="meta">{rangeLabel(data)}</p>
      {data.results.length > 0 && (
        <div className="table-wrap">
          <table>
            <thead>
              <tr>
                <th scope="col">Address</th>
                <th scope="col" className="num">
                  Price
                </th>
                <th scope="col" className="num">
                  Beds
                </th>
                <th scope="col" className="num">
                  Baths
                </th>
                <th scope="col" className="num">
                  Sqft
                </th>
                <th scope="col">Source</th>
                <th scope="col">Listed</th>
                <th scope="col" className="num" title="Relative ranking score (higher is better)">
                  Relevance
                </th>
              </tr>
            </thead>
            <tbody>
              {data.results.map((listing) => (
                <tr key={`${listing.source}|${listing.id}`}>
                  <td>
                    <div className="address">{listing.address}</div>
                    <small>
                      {listing.city}, {listing.state} {listing.zip}
                    </small>
                    <small className="desc">{listing.description}</small>
                  </td>
                  <td className="num">{money(listing.price)}</td>
                  <td className="num">{listing.bedrooms}</td>
                  <td className="num">{listing.bathrooms}</td>
                  <td className="num">{listing.sqft.toLocaleString()}</td>
                  <td>
                    <span className="source">{listing.source}</span>
                  </td>
                  <td>{listing.listedDate}</td>
                  <td className="num score">{listing.relevanceScore.toFixed(4)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      {data.totalPages > 0 && (
        <Pagination
          page={page}
          totalPages={data.totalPages}
          loading={loading}
          onPrev={onPrev}
          onNext={onNext}
        />
      )}
    </section>
  );
}
