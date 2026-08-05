import { getRentalEstateByIdUseCase } from '@/di/container'
import { useQuery } from '@tanstack/react-query'
import { useRentalEstateStore } from '../stores/rentalEstateStore'

export const useRentalEstateDetail = (id: string) => {
  const setSelectedEstate = useRentalEstateStore(
    (state) => state.setSelectedEstate
  )

  return useQuery({
    queryKey: ['rentalEstate', id],
    queryFn: async () => {
      const data = await getRentalEstateByIdUseCase.execute(id)
      setSelectedEstate(data)
      return data
    },
    enabled: !!id,
  })
}
