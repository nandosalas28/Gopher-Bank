import { Layout } from './components/Layout';
import { DashboardView } from './features/DashboardView';
import { LoginView } from './features/LoginView';
import { useStore } from './store';

function App() {
  const { user } = useStore();

  if (!user) {
    return <LoginView />;
  }

  return (
    <Layout>
      <DashboardView />
    </Layout>
  );
}

export default App;
