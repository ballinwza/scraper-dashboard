import { GetRentalEstateById } from '@/application/usecases/rental_estate/get_rental_estate_by_id.usecase';
import { RentalEstateRepositoryImpl } from '@/infrastructure/repositories/rental_estate.repository.impl';

const rentalEstateRepository = new RentalEstateRepositoryImpl();
export const getRentalEstateByIdUseCase = new GetRentalEstateById(
  rentalEstateRepository
);
