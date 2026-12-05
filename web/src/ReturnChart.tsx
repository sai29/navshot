import {
  LineChart,
  Line,
  XAxis,
  YAxis,
  Tooltip,
  ResponsiveContainer,
} from 'recharts'
import type { ReturnPoint } from './types'

type ReturnChartProps = {
  data: ReturnPoint[]
}

export function ReturnsChart({data}: ReturnChartProps) {
  return (
    <ResponsiveContainer width="100%" height={360}>
      <LineChart data={data}>
        <XAxis dataKey="date" minTickGap={40} />
        <YAxis />
        <Tooltip />
        <Line type="monotone" dataKey="ret_1y" dot={false} />
      </LineChart>
    </ResponsiveContainer>
  )
}