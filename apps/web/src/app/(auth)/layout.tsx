// =============================================================================
// Auth Layout - Layout for login/signup pages
// =============================================================================

import Link from "next/link";
import { Code2 } from "lucide-react";

export default function AuthLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <div className="min-h-screen flex">
      {/* Left Panel - Branding */}
      <div className="hidden lg:flex lg:flex-1 lg:flex-col lg:justify-between bg-zinc-900 text-white p-10">
        <div>
          <Link href="/" className="flex items-center gap-2">
            <Code2 className="h-8 w-8 text-blue-500" />
            <span className="text-xl font-bold">DevOpsee</span>
          </Link>
        </div>

        <div className="space-y-6">
          <h1 className="text-4xl font-bold leading-tight">
            Code from anywhere,
            <br />
            on any device.
          </h1>
          <p className="text-lg text-zinc-400 max-w-md">
            The cloud-based IDE that lets you code from your browser. No setup
            required. Start coding in seconds.
          </p>
          <div className="flex gap-8 text-zinc-400">
            <div>
              <div className="text-2xl font-bold text-white">50+</div>
              <div className="text-sm">Languages</div>
            </div>
            <div>
              <div className="text-2xl font-bold text-white">10k+</div>
              <div className="text-sm">Developers</div>
            </div>
            <div>
              <div className="text-2xl font-bold text-white">99.9%</div>
              <div className="text-sm">Uptime</div>
            </div>
          </div>
        </div>

        <div className="text-sm text-zinc-500">
          © 2024 DevOpsee. All rights reserved.
        </div>
      </div>

      {/* Right Panel - Form */}
      <div className="flex flex-1 flex-col justify-center px-4 py-12 sm:px-6 lg:px-20 xl:px-24 bg-white dark:bg-zinc-950">
        <div className="mx-auto w-full max-w-sm">
          {/* Mobile Logo */}
          <div className="lg:hidden flex justify-center mb-8">
            <Link href="/" className="flex items-center gap-2">
              <Code2 className="h-8 w-8 text-blue-500" />
              <span className="text-xl font-bold">DevOpsee</span>
            </Link>
          </div>

          {children}
        </div>
      </div>
    </div>
  );
}
