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
  Label,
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
        // Format dates for the API query (mm/dd/yyyy format)
        const formatDate = (dateStr: string) => {
          if (!dateStr) return '';
          try {
            const date = new Date(dateStr);
            if (isNaN(date.getTime())) {
              console.error('Invalid date:', dateStr);
              return '';
            }
            const month = (date.getMonth() + 1).toString().padStart(2, '0');
            const day = date.getDate().toString().padStart(2, '0');
            const year = date.getFullYear();
            return `${month}/${day}/${year}`;
          } catch (err) {
            console.error('Error formatting date:', err);
            return '';
          }
        };

        const fromDate = filters.fromDate ? formatDate(filters.fromDate) : '';
        const toDate = filters.toDate ? formatDate(filters.toDate) : '';
        
        console.log('Input dates:', { fromDate: filters.fromDate, toDate: filters.toDate });
        console.log('Formatted dates:', { fromDate, toDate });
        
        // Only validate dates if both are provided
        if (fromDate && toDate) {
          const fromDateObj = new Date(fromDate);
          const toDateObj = new Date(toDate);
          if (isNaN(fromDateObj.getTime()) || isNaN(toDateObj.getTime())) {
            console.log('Invalid date format, skipping validation');
          } else if (fromDateObj > toDateObj) {
            setError('From date cannot be later than To date');
            return; // Don't make the API call if dates are invalid
          }
        }

        // Build the query URL with role-specific parameters
        const queryParams = new URLSearchParams({
          ...(fromDate && { from: fromDate }),
          ...(toDate && { to: toDate }),
          limit: filters.limit.toString(),
          // Add user_id for patient and physician roles
          ...(user?.role !== 'admin' && user?.id && { user_id: user.id.toString() })
        }).toString();
        
        console.log('Current user:', {
          id: user?.id,
          role: user?.role,
          name: user?.name
        });
        console.log('API query params:', queryParams);
        const role = user?.role || 'patient';
        console.log('Using role:', role);
        
        const response = await fetch(`http://localhost:8080/analytics/top-drugs?${queryParams}`, {
          headers: {
            'accept': 'application/json',
            'X-Role': role
          }
        });

        if (!response.ok) {
          const errorText = await response.text();
          throw new Error(`HTTP error! status: ${response.status}, details: ${errorText}`);
        }
        
        const responseData = await response.json();
        
        // Handle null or empty response
        if (!responseData) {
          console.log('No data returned from the API');
          setData([]);
          return;
        }

        // Ensure responseData is an array
        const dataArray = Array.isArray(responseData) ? responseData : [];
        
        // Map backend response format to frontend format
        const mappedData = dataArray.map((drug: any) => ({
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

  if (isLoading) return <div role="status" aria-live="polite">Loading analytics data...</div>;
  if (error) return <div role="alert" aria-live="assertive">{error}</div>;

  return (
    <PageWrapper>
      <Container role="main" aria-label="Prescription Analytics Dashboard">
        <Header>
        <Title>Top Prescribed Drugs</Title>
        <FiltersContainer role="search" aria-label="Date range filters">
          <div style={{ display: 'flex', flexDirection: 'column', gap: '4px' }}>
            <label 
              htmlFor="fromDate" 
              style={{ 
                fontSize: '0.875rem',
                color: '#666',
                fontWeight: '500'
              }}
            >
              From Date (mm/dd/yyyy)
            </label>
            <Input
              id="fromDate"
              type="date"
              value={filters.fromDate}
              max={filters.toDate || undefined}
              onChange={(e) => {
                const newDate = e.target.value;
                console.log('New from date:', newDate);
                setError(null); // Clear any existing errors
                setFilters(prev => ({ ...prev, fromDate: newDate }));
              }}
              aria-label="From date (mm/dd/yyyy)"
              style={{ marginTop: '0' }}
            />
          </div>
          <div style={{ display: 'flex', flexDirection: 'column', gap: '4px' }}>
            <label 
              htmlFor="toDate"
              style={{ 
                fontSize: '0.875rem',
                color: '#666',
                fontWeight: '500'
              }}
            >
              To Date (mm/dd/yyyy)
            </label>
            <Input
              id="toDate"
              type="date"
              value={filters.toDate}
              min={filters.fromDate || undefined}
              onChange={(e) => {
                const newDate = e.target.value;
                console.log('New to date:', newDate);
                setError(null); // Clear any existing errors
                setFilters(prev => ({ ...prev, toDate: newDate }));
              }}
              aria-label="To date (mm/dd/yyyy)"
              style={{ marginTop: '0' }}
            />
          </div>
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

      <ChartContainer role="region" aria-label="Prescription analytics chart">
        <ResponsiveContainer width="100%" height="100%">
          <BarChart data={data}>
            <CartesianGrid strokeDasharray="3 3" />
            <XAxis dataKey="name" />
            <YAxis />
            <Tooltip />
            <Bar dataKey="count" fill="#0066cc" name="Prescription Count" role="graphics-symbol" aria-label="Number of prescriptions" />
            <Bar dataKey="totalQuantity" fill="#00cc66" name="Total Quantity" role="graphics-symbol" aria-label="Total quantity prescribed" />
          </BarChart>
        </ResponsiveContainer>
      </ChartContainer>

      <Table role="region" aria-label="Prescription data table">
        <caption style={{ position: 'absolute', width: '1px', height: '1px', padding: '0', margin: '-1px', overflow: 'hidden', clip: 'rect(0, 0, 0, 0)', whiteSpace: 'nowrap', border: '0' }}>
          Detailed prescription data showing drug names, prescription counts, and total quantities
        </caption>
        <thead>
          <tr>
            <Th scope="col">Drug Name</Th>
            <Th scope="col">Prescription Count</Th>
            <Th scope="col">Total Quantity</Th>
          </tr>
        </thead>
        <tbody>
          {data.map((drug) => (
            <tr key={drug.id}>
              <Td>{drug.name}</Td>
              <Td aria-label="Prescription Count">{drug.count}</Td>
              <Td aria-label="Total Quantity">{drug.totalQuantity}</Td>
            </tr>
          ))}
        </tbody>
      </Table>
    </Container>
    </PageWrapper>
  );
}