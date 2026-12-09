export type ReturnPoint = {
  date: string
  ret_1m: number | null
  ret_3m: number | null
  ret_6m: number | null
  ret_1y: number | null

}

export type SchemeOption = {
  code: string
  label: string
}

export type Horizon = 'ret_1m' | 'ret_3m' | 'ret_6m' | 'ret_1y'