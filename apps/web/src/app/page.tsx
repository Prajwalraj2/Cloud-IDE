import Link from "next/link";
import { Code2, ArrowRight, Zap, Globe, Shield } from "lucide-react";
import { Button } from "@/components/ui/button";

export default function Home() {
  return (
    <div className="min-h-screen flex flex-col">
      
      {/* Header */}
      <header className="border-b">
        <div className="container mx-auto px-4 h-16 flex items-center justify-between">
          <Link href="/" className="flex items-center gap-2">
            <Code2 className="h-7 w-7 text-blue-600" />
            <span className="text-xl font-bold">DevOpsee</span>
          </Link>
          <div className="flex items-center gap-4">
            <Link href="/login">
              <Button variant="ghost">Sign in</Button>
            </Link>
            <Link href="/signup">
              <Button>Get Started</Button>
            </Link>
          </div>
        </div>
      </header>

      {/* Hero Section */}
      <main className="flex-1">
        <section className="container mx-auto px-4 py-24 text-center">
          <div className="inline-flex items-center gap-2 rounded-full bg-blue-100 dark:bg-blue-900 px-4 py-1.5 text-sm text-blue-700 dark:text-blue-200 mb-6">
            <Zap className="h-4 w-4" />
            Now with instant workspace startup
          </div>
          <h1 className="text-4xl md:text-6xl font-bold tracking-tight mb-6 max-w-4xl mx-auto">
            Code from anywhere,
            <br />
            <span className="text-blue-600">on any device.</span>
          </h1>
          <p className="text-xl text-muted-foreground max-w-2xl mx-auto mb-8">
            The cloud-based IDE that lets you spin up development environments
            in seconds. No setup required. Just code.
          </p>
          <div className="flex flex-col sm:flex-row gap-4 justify-center">
            <Link href="/signup">
              <Button size="lg" className="gap-2">
                Start Coding Free
                <ArrowRight className="h-4 w-4" />
              </Button>
            </Link>
            <Link href="/login">
              <Button size="lg" variant="outline">
                Sign In
              </Button>
            </Link>
          </div>
        </section>

        {/* Features Section */}
        <section className="border-t bg-muted/30 py-24">
          <div className="container mx-auto px-4">
            <h2 className="text-3xl font-bold text-center mb-12">
              Everything you need to code
            </h2>
            <div className="grid md:grid-cols-3 gap-8">
              <div className="text-center p-6">
                <div className="inline-flex items-center justify-center w-12 h-12 rounded-lg bg-blue-100 dark:bg-blue-900 mb-4">
                  <Zap className="h-6 w-6 text-blue-600" />
                </div>
                <h3 className="text-xl font-semibold mb-2">Instant Setup</h3>
                <p className="text-muted-foreground">
                  Spin up a fully configured development environment in seconds.
                  No more &quot;works on my machine&quot; issues.
                </p>
              </div>
              <div className="text-center p-6">
                <div className="inline-flex items-center justify-center w-12 h-12 rounded-lg bg-green-100 dark:bg-green-900 mb-4">
                  <Globe className="h-6 w-6 text-green-600" />
                </div>
                <h3 className="text-xl font-semibold mb-2">Code Anywhere</h3>
                <p className="text-muted-foreground">
                  Access your workspace from any device with a browser.
                  Chromebook, iPad, or your desktop.
                </p>
              </div>
              <div className="text-center p-6">
                <div className="inline-flex items-center justify-center w-12 h-12 rounded-lg bg-purple-100 dark:bg-purple-900 mb-4">
                  <Shield className="h-6 w-6 text-purple-600" />
                </div>
                <h3 className="text-xl font-semibold mb-2">Secure by Default</h3>
                <p className="text-muted-foreground">
                  Each workspace runs in isolated containers with enterprise-grade
                  security. Your code is always safe.
                </p>
              </div>
            </div>
          </div>
        </section>

        {/* Templates Section */}
        <section className="py-24">
          <div className="container mx-auto px-4 text-center">
            <h2 className="text-3xl font-bold mb-4">
              Start with your favorite stack
            </h2>
            <p className="text-muted-foreground mb-12 max-w-xl mx-auto">
              Choose from pre-configured templates or import from GitHub
            </p>
            <div className="flex flex-wrap justify-center gap-4">
              {[
                { name: "Node.js", icon: "🟢" },
                { name: "Python", icon: "🐍" },
                { name: "Go", icon: "🔵" },
                { name: "Rust", icon: "🦀" },
                { name: "React", icon: "⚛️" },
                { name: "Java", icon: "☕" },
              ].map((tech) => (
                <div
                  key={tech.name}
                  className="flex items-center gap-2 px-4 py-2 rounded-full border bg-background"
                >
                  <span className="text-xl">{tech.icon}</span>
                  <span className="font-medium">{tech.name}</span>
                </div>
              ))}
            </div>
          </div>
        </section>
      </main>

      {/* Footer */}
      <footer className="border-t py-8">
        <div className="container mx-auto px-4 text-center text-muted-foreground">
          <p>© 2024 DevOpsee. Built for developers, by developers.</p>
        </div>
      </footer>
    </div>
  );
}
