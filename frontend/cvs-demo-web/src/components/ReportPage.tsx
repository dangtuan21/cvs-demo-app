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

export function ReportPage() {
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
        // Format dates for the API query
        const fromDate = filters.fromDate ? new Date(filters.fromDate).toLocaleDateString('en-US') : '';
        const toDate = filters.toDate ? new Date(filters.toDate).toLocaleDateString('en-US') : '';
        
        // Build the query URL
        const queryParams = new URLSearchParams({
          ...(fromDate && { from: fromDate }),
          ...(toDate && { to: toDate }),
          limit: filters.limit.toString()
        }).toString();
        
        console.log('Current user:', user);
        const role = user?.role || 'patient';
        console.log('Using role:', role);
        
        const response = await fetch(`http://localhost:8080/analytics/top-drugs?${queryParams}`, {
          headers: {
            'accept': 'application/json',
            'X-Role': role
          }
        });

        if (!response.ok) {
          throw new Error(`HTTP error! status: ${response.status}`);
        }
        
        const responseData = await response.json();
        // Map backend response format to frontend format
        const mappedData = responseData.map((drug: any) => ({
          id: drug.drug_id,
          name: drug.drug_name,
          count: drug.prescriptions_count,
          totalQuantity: drug.total_quantity
        }));
        setData(mappedData);
      } catch (err) {
        setError('Failed to fetch data: ' + (err instanceof Error ? err.message : 'Unknown error'));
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