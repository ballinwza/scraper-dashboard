import { RentalEstateResponseDTO } from '@/application/dto/rental_estate.dto';
import { RentalEstate } from '@/domain/entities/rental_estate';

export class RentalEstateMapper {
  static toDomain(dto: RentalEstateResponseDTO): RentalEstate {
    return {
      ...dto,
    };
  }
}
