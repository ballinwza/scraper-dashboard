import { RentalEstateResponseDTO } from '@/application/dto/rental_estate.dto'
import { RentalEstate } from '@/domain/entities/rental_estate'
import { IRentalEstateRepository } from '@/domain/repositories/rental_estate.repository'
import { createCachedUseCase } from '@/shared/utils/cacheHelper'
import { axiosClient } from '../api/axios_client'
import { RentalEstateMapper } from '../mappers/rental_estate.mapper'

export class RentalEstateRepositoryImpl implements IRentalEstateRepository {
  async getRentalEstateById(id: string): Promise<RentalEstate> {
    const getCachedRentalEstate = createCachedUseCase(
      async (estateId: string) => {
        const response = await axiosClient.get<RentalEstateResponseDTO>(
          `/rental/estate/${estateId}`
        )
        return RentalEstateMapper.toDomain(response.data)
      },
      [`rental-estate-by-id-${id}`],
      {
        tags: ['rental-estate-all', `rental-estate-${id}`],
      }
    )

    return await getCachedRentalEstate(id)
  }
}
