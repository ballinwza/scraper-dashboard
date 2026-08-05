export interface RentalEstate {
  id: string;
  title: string;
  description: string;
  date_posted: string;
  formal_name: string;
  property_type: string;
  price: number;
  bedrooms: number;
  bathrooms: number;
  area_sqm: number;
  image_url: string;
  location: string;
  source_url: string;
  latitude: number;
  longitude: number;
  created_at: string;
  updated_at: string;
}
