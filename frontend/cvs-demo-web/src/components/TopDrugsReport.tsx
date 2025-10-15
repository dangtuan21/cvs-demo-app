import { useState, useEffect } from 'react';
import { useAuth } from '../contexts/AuthContext';
import type { TopDrug, TopDrugsFilters } from '../types/types';
import { BarChart, Bar, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer } from 'recharts';
import {
  PageWrapper,
  ReportContainer as Container,
  Header,
  Title,
  FiltersContainer,
  Input,
  Select,
  Table,
  Th,
  Td,
  ChartContainer,
} from '../styles/GlobalStyles';

// Mock data for demonstration
const MOCK_DATA: TopDrug[] = [
  { id: 1, name: 'Aspirin', count: 150, totalQuantity: 4500 },
  { id: 2, name: 'Ibuprofen', count: 120, totalQuantity: 3600 },
  { id: 3, name: 'Paracetamol', count: 100, totalQuantity: 3000 },
  { id: 4, name: 'Amoxicillin', count: 80, totalQuantity: 2400 },
  { id: 5, name: 'Omeprazole', count: 60, totalQuantity: 1800 },
];

export function TopDrugsReport() {
  const { user } = useAuth();
  const [filters, setFilters] = useState<TopDrugsFilters>({
    fromDate: '',
    toDate: '',
    limit: 10,
  });
  const [data, setData] = useState<TopDrug[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const fetchData = async () => {
      setIsLoading(true);
      setError(null);
      
      try {
        // In a real app, this would be an API call
        await new Promise(resolve => setTimeout(resolve, 500));
        
        // Simulate filtering based on user role
        let filteredData = [...MOCK_DATA];
        if (user?.role === 'physician') {
          // In real app, would filter by physician's patients
          filteredData = filteredData.map(drug => ({
            ...drug,
            count: Math.floor(drug.count * 0.4),
            totalQuantity: Math.floor(drug.totalQuantity * 0.4),
          }));
        } else if (user?.role === 'patient') {
          // In real app, would filter to show only patient's prescriptions
          filteredData = filteredData.map(drug => ({
            ...drug,
            count: Math.floor(drug.count * 0.1),
            totalQuantity: Math.floor(drug.totalQuantity * 0.1),
          }));
        }
        
        setData(filteredData.slice(0, filters.limit));
      } catch (err) {
        setError('Failed to fetch data');
      } finally {
        setIsLoading(false);
      }
    };

    fetchData();
  }, [filters, user]);

  if (isLoading) return <div>Loading...</div>;
  if (error) return <div role="alert">{error}</div>;

  return (
    <PageWrapper>
      <Container>
        <Header>
        <Title>Top Prescribed Drugs</Title>
        <FiltersContainer>
          <Input
            type="date"
            value={filters.fromDate}
            onChange={(e) => setFilters(prev => ({ ...prev, fromDate: e.target.value }))}
            aria-label="From date"
          />
          <Input
            type="date"
            value={filters.toDate}
            onChange={(e) => setFilters(prev => ({ ...prev, toDate: e.target.value }))}
            aria-label="To date"
          />
          <Select
            value={filters.limit}
            onChange={(e) => setFilters(prev => ({ ...prev, limit: Number(e.target.value) }))}
            aria-label="Limit results"
          >
            <option value={5}>Top 5</option>
            <option value={10}>Top 10</option>
            <option value={20}>Top 20</option>
          </Select>
        </FiltersContainer>
      </Header>

      <ChartContainer>
        <ResponsiveContainer width="100%" height="100%">
          <BarChart data={data}>
            <CartesianGrid strokeDasharray="3 3" />
            <XAxis dataKey="name" />
            <YAxis />
            <Tooltip />
            <Bar dataKey="count" fill="#0066cc" name="Prescription Count" />
            <Bar dataKey="totalQuantity" fill="#00cc66" name="Total Quantity" />
          </BarChart>
        </ResponsiveContainer>
      </ChartContainer>

      <Table>
        <thead>
          <tr>
            <Th>Drug Name</Th>
            <Th>Prescription Count</Th>
            <Th>Total Quantity</Th>
          </tr>
        </thead>
        <tbody>
          {data.map((drug) => (
            <tr key={drug.id}>
              <Td>{drug.name}</Td>
              <Td>{drug.count}</Td>
              <Td>{drug.totalQuantity}</Td>
            </tr>
          ))}
        </tbody>
      </Table>
    </Container>
    </PageWrapper>
  );
}