import { RentalEstate } from '../entities/rental_estate';

export interface IRentalEstateRepository {
  getRentalEstateById(id: string): Promise<RentalEstate>;
}
