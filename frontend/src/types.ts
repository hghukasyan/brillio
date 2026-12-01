export type RankedListing = {
  id: string;
  source: string;
  address: string;
  city: string;
  state: string;
  zip: string;
  price: number;
  bedrooms: number;
  bathrooms: number;
  sqft: number;
  listedDate: string;
  status: string;
  description: string;
  relevanceScore: number;
};

export type SearchResponse = {
  results: RankedListing[];
  page: number;
  pageSize: number;
  totalResults: number;
  totalPages: number;
};

export type SearchForm = {
  targetBudget: string;
  minPrice: string;
  maxPrice: string;
  minBedrooms: string;
  city: string;
  keyword: string;
  pageSize: string;
};

export const initialForm: SearchForm = {
  targetBudget: "450000",
  minPrice: "",
  maxPrice: "",
  minBedrooms: "",
  city: "",
  keyword: "",
  pageSize: "5",
};
