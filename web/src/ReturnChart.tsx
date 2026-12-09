import {
  LineChart,
  Line,
  XAxis,
  YAxis,
  Tooltip,
  ResponsiveContainer,
} from 'recharts'

type ReturnChartProps = {
  data: { date: string; ret: number}[]
}

export function ReturnsChart({data}: ReturnChartProps) {
  return (
    <ResponsiveContainer width="100%" height={360}>
      <LineChart data={data}>
      <XAxis dataKey="date" minTickGap={48} tick={{ fontSize: 12, fill: '#6f675e' }} tickLine={false} />
      <YAxis tick={{ fontSize: 12, fill: '#6f675e' }} axisLine={false} tickLine={false} width={48} />
      <Tooltip />
      <Line type="monotone" dataKey="ret" dot={false} stroke="#1f4d3a" strokeWidth={2} />
      </LineChart>
    </ResponsiveContainer>
  )
}