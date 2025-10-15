import { useState } from 'react';
import type { FormEvent } from 'react';
import { useAuth } from '../contexts/AuthContext';
import { Role, getUsernamesByRole, getRoleDisplay } from '../common/global';
import {
  LoginContainer,
  LoginForm,
  Title,
  InputGroup,
  Label,
  Input,
  Button,
  ErrorMessage,
} from '../styles/GlobalStyles';

export function LoginPage() {
  const { login } = useAuth();
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [isLoading, setIsLoading] = useState(false);

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setError('');
    setIsLoading(true);

    try {
      await login(username, password);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to login');
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <LoginContainer>
      <LoginForm onSubmit={handleSubmit} aria-label="Login form">
        <Title>Login</Title>
        <div style={{ marginBottom: '1rem', fontSize: '0.9rem', color: '#666' }}>
          Available users:
          <ul style={{ marginTop: '0.5rem', paddingLeft: '1.5rem' }}>
            {Object.entries(getUsernamesByRole()).map(([role, usernames]) => (
              <li key={role}>
                {getRoleDisplay(role as Role)} users: {usernames.join(', ')}
              </li>
            ))}
          </ul>
          <p style={{ marginTop: '0.5rem', fontStyle: 'italic' }}>Password can be anything</p>
        </div>
        <InputGroup>
          <Label htmlFor="username">Username</Label>
          <Input
            id="username"
            type="text"
            value={username}
            onChange={(e) => setUsername(e.target.value)}
            required
            aria-label="Username"
            aria-required="true"
          />
        </InputGroup>
        <InputGroup>
          <Label htmlFor="password">Password</Label>
          <Input
            id="password"
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
            aria-label="Password"
            aria-required="true"
          />
        </InputGroup>
        <Button type="submit" disabled={isLoading}>
          {isLoading ? 'Logging in...' : 'Login'}
        </Button>
        {error && <ErrorMessage role="alert">{error}</ErrorMessage>}
      </LoginForm>
    </LoginContainer>
  );
}