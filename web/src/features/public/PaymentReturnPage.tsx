import { Link } from "react-router-dom";

export function PaymentReturnPage() {
  let reference: string | null = null;
  try {
    reference = window.sessionStorage.getItem("booking-payment-reference");
  } catch (error) {
    console.error("Could not retrieve booking reference", error);
  }

  return (
    <section className="public-section">
      <div className="public-container">
        <h1>Payment verification</h1>
        <p>Returning from checkout does not confirm payment. The hotel will verify the provider's payment notification before confirming your reservation.</p>
        {reference && <p>Your reservation reference: <strong>{reference}</strong></p>}
        <p>If payment was made but you do not receive confirmation, contact the hotel with your reservation reference.</p>
        <Link to="/contact">Contact the hotel</Link>
      </div>
    </section>
  );
}
