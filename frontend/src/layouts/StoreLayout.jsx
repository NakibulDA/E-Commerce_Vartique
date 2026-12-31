import { Outlet } from "react-router-dom";
import Header from "../components/store/Header.jsx";
import { Footer } from "../components/store/Sections.jsx";
import ProductModal from "../components/store/ProductModal.jsx";
import CartDrawer from "../components/store/CartDrawer.jsx";
import Chat from "../components/store/Chat.jsx";

export default function StoreLayout() {
  return <>
    <Header />
    <Outlet />
    <Footer />
    <ProductModal />
    <CartDrawer />
    <Chat />
  </>;
}
