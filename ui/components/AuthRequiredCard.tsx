import Link from "next/link";
import Image from "next/image";

export default function AuthRequiredCard() {
  return (
    <section className="card overflow-hidden bg-base-100 shadow-xl">
      <figure className="bg-base-300">
        <Image
          src="/social-preview.jpg"
          alt="Move"
          width={1376}
          height={768}
          className="max-h-[32rem] w-full object-cover"
          priority
        />
      </figure>
      <div className="card-body">
        <h2 className="card-title text-3xl">Move</h2>
        <p className="max-w-2xl text-base-content/70">
          Sign in or sign up to open your workspace.
        </p>
        <div className="card-actions justify-start">
          <Link href="/login" className="btn btn-primary">
            Sign in or sign up
          </Link>
        </div>
      </div>
    </section>
  );
}
