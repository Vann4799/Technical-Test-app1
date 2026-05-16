import { z } from 'zod'

export const mahasiswaSchema = z.object({
  nim: z.string().trim().min(1, 'NIM wajib diisi'),
  nama: z.string().trim().min(1, 'Nama wajib diisi'),
  umur: z.coerce.number().min(1, 'Umur wajib lebih dari 0'),
  tanggal_lahir: z.string().trim().min(1, 'Tanggal lahir wajib diisi'),
  alamat: z.string().trim().min(1, 'Alamat wajib diisi'),
  email: z
    .string()
    .trim()
    .optional()
    .or(z.literal(''))
    .refine((value) => !value || /\S+@\S+\.\S+/.test(value), 'Email tidak valid'),
  jurusan_id: z.coerce.number().min(1, 'Jurusan wajib dipilih'),
})

