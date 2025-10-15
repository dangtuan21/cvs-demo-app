import { useAuth, AuthProvider } from './contexts/AuthContext';
import { LoginPage } from './components/LoginPage';
import { ReportPage } from './components/ReportPage';
import {
  AppContainer,
  NavBar,
  NavContent,
  MainContent,
  LogoutButton,
  GlobalStyles,
} from './styles/GlobalStyles';

function AppContent() {
  const { user, logout } = useAuth();

  if (!user) {
    return <LoginPage />;
  }

  return (
    <AppContainer>
      <NavBar>
        <NavContent>
          <span>Welcome, {user.name}</span>
          <LogoutButton onClick={logout}>Logout</LogoutButton>
        </NavContent>
      </NavBar>
      <MainContent>
                  <ReportPage />
      </MainContent>
    </AppContainer>
  );
}

function App() {
  return (
    <AuthProvider>
      <AppContent />
    </AuthProvider>
  );
}

export default App;
