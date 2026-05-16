import { z } from 'zod'

export const jurusanSchema = z.object({
  nama_jurusan: z.string().trim().min(3, 'Nama jurusan minimal 3 karakter'),
  fakultas: z.string().trim().min(1, 'Fakultas wajib diisi'),
  jenjang: z.string().trim().min(1, 'Jenjang wajib diisi'),
})

