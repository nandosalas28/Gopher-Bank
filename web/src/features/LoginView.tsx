import { zodResolver } from '@hookform/resolvers/zod';
import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { z } from 'zod';
import { Logo } from '../components/Logo';
import { Button } from '../components/ui/Button';
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '../components/ui/Card';
import { Input } from '../components/ui/Input';
import { useStore } from '../store';

const loginSchema = z.object({
  email: z.string().email('Please enter a valid email address'),
  password: z.string().nonempty('Password is required'),
});

type LoginFormValues = z.infer<typeof loginSchema>;

export const LoginView = () => {
  const [authError, setAuthError] = useState('');

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<LoginFormValues>({
    resolver: zodResolver(loginSchema),
  });

  const { login } = useStore();

  const onSubmit = async (data: LoginFormValues) => {
    try {
      setAuthError('');
      await login(data.email, data.password);
    } catch (error: any) {
      console.log(error);
      setAuthError('Invalid credentials');
    }
  };

  return (
    <div className="min-h-screen flex bg-slate-50">
      {/* Left side - Marketing */}
      <div className="hidden lg:flex flex-1 flex-col justify-center px-12 lg:px-24 bg-blue-600 text-white">
        <div className="max-w-lg">
          <div className="flex items-center gap-3 mb-8">
            <Logo className="h-12 w-12 text-white" />
            <h1 className="text-3xl font-bold tracking-tight">Gopher Bank</h1>
          </div>
          <h2 className="text-4xl font-bold mb-4 leading-tight">
            Modern banking for the digital age.
          </h2>
          <p className="text-blue-100 text-lg mb-8">
            Experience seamless, secure, and fast financial services tailored
            for your lifestyle. Manage your accounts, transfer funds, and track
            your spending all in one place.
          </p>
          <div className="grid grid-cols-2 gap-6 mt-12 bg-blue-700/30 p-6 rounded-2xl backdrop-blur-sm border border-blue-500/30">
            <div>
              <div className="text-2xl font-bold mb-1">0%</div>
              <div className="text-blue-200 text-sm">Hidden Fees</div>
            </div>
            <div>
              <div className="text-2xl font-bold mb-1">24/7</div>
              <div className="text-blue-200 text-sm">Customer Support</div>
            </div>
          </div>
        </div>
      </div>

      {/* Right side - Login */}
      <div className="flex-1 flex flex-col justify-center px-4 sm:px-6 lg:px-20 xl:px-24 w-full">
        <div className="mx-auto w-full max-w-sm lg:w-96">
          <div className="lg:hidden flex items-center gap-2 mb-8 justify-center">
            <Logo className="h-10 w-10 text-blue-600" />
            <h1 className="text-2xl font-bold text-slate-900 tracking-tight">
              Gopher Bank
            </h1>
          </div>

          <Card className="border-0 shadow-xl bg-white/50 backdrop-blur-xl sm:border sm:bg-white sm:backdrop-blur-none">
            <CardHeader className="space-y-2 pb-6">
              <CardTitle className="text-2xl text-center">
                Welcome back
              </CardTitle>
              <CardDescription className="text-center text-base">
                Sign in to your account to continue
              </CardDescription>
            </CardHeader>
            <CardContent>
              <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
                {authError && (
                  <div className="bg-red-50 text-red-600 p-3 rounded-md text-sm border border-red-200 text-center font-medium">
                    {authError}
                  </div>
                )}

                <div className="space-y-4 rounded-md shadow-sm">
                  <Input
                    label="Email address"
                    id="email"
                    type="email"
                    autoComplete="email"
                    disabled={isSubmitting}
                    error={errors.email?.message}
                    {...register('email')}
                    defaultValue="client8@bank.local"
                  />
                  <Input
                    label="Password"
                    id="password"
                    type="password"
                    autoComplete="current-password"
                    disabled={isSubmitting}
                    error={errors.password?.message}
                    {...register('password')}
                    defaultValue="password"
                  />
                </div>

                <div className="flex items-center justify-between pb-2">
                  <div className="flex items-center">
                    <input
                      id="remember-me"
                      name="remember-me"
                      type="checkbox"
                      className="h-4 w-4 rounded border-slate-300 text-blue-600 focus:ring-blue-600"
                    />
                    <label
                      htmlFor="remember-me"
                      className="ml-2 block text-sm text-slate-900"
                    >
                      Remember me
                    </label>
                  </div>

                  <div className="text-sm">
                    <a
                      href="#"
                      className="font-semibold text-blue-600 hover:text-blue-500"
                    >
                      Forgot password?
                    </a>
                  </div>
                </div>

                <Button
                  type="submit"
                  className="w-full h-11 text-base"
                  isLoading={isSubmitting}
                  disabled={isSubmitting}
                >
                  Sign in
                </Button>
              </form>
            </CardContent>
          </Card>
        </div>
      </div>
    </div>
  );
};
