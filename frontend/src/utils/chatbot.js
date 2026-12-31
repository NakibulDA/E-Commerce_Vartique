// Multilingual (EN/ES/BN/AR) store assistant, ported unchanged from the original index.html.
import { money } from "./format.js";
import { storeStatus as status, PHONE, EMAIL } from "./hours.js";

const CATS=["Fashion Jewelry","Perfume","Handbags","Keychains","Backpacks","Plush Toys","Gifts & Home Decor","Mobile Accessories"].map(name=>({name}));
let P=[];
/** Give the assistant the current product list. */
export function setProducts(list){P=list}
const catList=CATS.map(c=>c.name).join(", ");
const KB=[
 [/hour|open|close|time|today|sunday|weekend/,()=>{const st=status();return`We're open Monday to Saturday 10 AM – 9 PM, and Sunday 11 AM – 7 PM. ${st.open?"We're open right now!":"We're closed right now."}`}],
 [/where|location|find|address|direction|level|floor|mall|park/,()=>"We're inside Springfield Town Center on the upper level, close to &pizza (the former JCPenney side)."],
 [/deliver|ship|send/,()=>"We offer FREE local delivery within 10 miles of Springfield Town Center on orders over $50. Choose \"Free local delivery\" in your bag."],
 [/pick ?up|reserve|hold/,()=>"Add items to your bag, choose Store pickup, and send us your order. We'll have it ready the same day at the store."],
 [/return|exchange|refund/,()=>"You can exchange items in store within 5 days of purchase."],
 [/gift|wrap|box|present|birthday|anniversary/,()=>"Yes! We have gift boxes and can pack your item ready to give. For gift ideas, try our perfume sets, jewelry and home decor."],
 [/pay|card|cash|apple|online/,()=>"You can pay online or in store when you pick up."],
 [/phone|call|contact|email|text|number/,()=>`Call or text us at ${PHONE}, or email ${EMAIL}.`],
 [/perfume|cologne|fragrance|scent|oud|attar/,()=>"We carry long-lasting original Dubai perfumes from Lattafa, Al Haramain and more. Tell me the perfume name (for example \"Yara Pink\" or \"Khamrah\") and I'll give you the latest price."],
 [/value|cheap|budget|3 for|three for|clone|affordable/,()=>"Our value perfumes are 1 for $9.99, 2 for $18, or 3 for $24, mix any scents! Tap \"Value Perfumes: Mix & Match\" in the shop, or tell me a scent name (like \"Golf Blue\" or \"Kiara\")."],
 [/magnet|souvenir|virginia|washington|opener|fridge/,()=>"Our Virginia and Washington D.C. souvenir magnets are $6.99 each. Special offer: Buy 5, Get 1 Free! Tap \"Souvenirs & Gifts\" to see them all."],
 [/jewel|necklace|earring|bracelet|ring|charm|bag|purse|tote|clutch|backpack|plush|toy|case|charger|cable|decor|keychain/,()=>"You'll find our jewelry, handbags, backpacks, keychains, plush toys, gifts and mobile accessories in our store at Springfield Town Center. Online, we're featuring original Dubai perfumes right now, with more collections coming soon."],
 [/price|cost|how much|cheap|deal|discount|sale|offer/,()=>"Holiday sale: original Dubai perfumes are 20% off right now! Tell me the product name and I'll give you its latest price."],
 [/stock|available|have|carry|sell/,()=>`We carry ${catList}. To check a specific item, call or text ${PHONE}.`],
 [/^(hi|hello|hey|salam|assalam)/,()=>"Hi! Welcome to Vartique World. Ask me about hours, location, delivery, exchanges or products."],
 [/thank/,()=>"You're welcome! Hope to see you at the store soon."]];
const STOP=new Set("price prices cost costs how much what whats is are the of for do you have perfume perfumes fragrance lattafa 100 please tell me about dubai original and want need buy this that show can get your price? any precio precios cuanto cuesta cuestan cual que tienen tienes hay del los las por favor quiero necesito este esta original perfume fragancia hola".split(" "));
const toks=t=>t.normalize("NFD").replace(/[\u0300-\u036f]/g,"").toLowerCase().replace(/[^a-z0-9 ]/g," ").split(/\s+/).filter(w=>w.length>=3&&!STOP.has(w));
const tm=(w,n)=>n===w||(n.length>=4&&w.startsWith(n))||(w.length>=4&&n.startsWith(w))||(w.length>=5&&n.length>=5&&w.slice(0,4)===n.slice(0,4));
export function findProducts(q){const qt=toks(q);if(!qt.length)return[];let best=0,res=[];
 for(const p of P){const nt=toks(p.name);const sc=qt.filter(w=>nt.some(n=>tm(w,n))).length;if(sc>best){best=sc;res=[p]}else if(sc===best&&sc>0)res.push(p)}
 return best?res.sort((a,b)=>toks(a.name).length-toks(b.name).length):[]}
function productReply(p){
 if(p.dubai)return `${p.name}\n${money(p.price)}  (was ${money(p.was)}) · Save 20%, holiday sale\n✓ 100% original Dubai perfume, guaranteed\n✓ Long-lasting fragrance\nBuy with confidence: pick it up today at Springfield Town Center, or get free local delivery on orders over $50.\nAny questions? Our store manager is happy to help: ${PHONE}.`;
 return `${p.name}\n${money(p.price)}\nOrder online for same-day pickup at Springfield Town Center, or get free local delivery on orders over $50.\nAny questions? Our store manager is happy to help: ${PHONE}.`}
function sayActions(btns){const w=document.createElement("div");w.className="acts";btns.forEach(([label,fn])=>{const b=document.createElement("button");b.type="button";b.textContent=label;b.addEventListener("click",fn);w.appendChild(b)});msgs.appendChild(w);msgs.scrollTop=msgs.scrollHeight}
const deacc=t=>t.normalize("NFD").replace(/[̀-ͯ]/g,"").toLowerCase();
const ESW=/\b(hola|buenas|buenos|precio|precios|cuanto|cuesta|cuestan|donde|esta|estan|abierto|abren|cierran|horario|hora|horas|envio|envios|entrega|entregan|domicilio|devolucion|devoluciones|devolver|regresar|cambio|cambiar|reembolso|regalo|regalos|caja|envolver|pago|pagar|tarjeta|efectivo|tienen|tienes|hay|gracias|quiero|necesito|cual|que|tienda|perfumes?|fragancia|olor|recoger|telefono|llamar|correo|juguete|peluche|ubicacion|centro|comercial|por favor|oferta|descuento|rebaja)\b/;
const isES=q=>/[¿¡ñ]/.test(q.toLowerCase())||ESW.test(deacc(q))&&!/\b(the|what|how|where|price|do you|are you|is it|cheap|value|budget|best|good|any|need|want|show)\b/.test(q.toLowerCase());
const KB_ES=[
 [/^(hola|buenas|buenos)/,()=>"¡Hola! Bienvenido a Vartique World. Pregúntame por el horario, la ubicación, la entrega, los cambios o el precio de cualquier producto."],
 [/gracias/,()=>"¡De nada! Esperamos verte pronto en la tienda."],
 [/hora|horario|abierto|abren|cierran|domingo|hoy/,()=>{const st=status();return`Abrimos de lunes a sábado de 10 AM a 9 PM, y el domingo de 11 AM a 7 PM. ${st.open?"¡Estamos abiertos ahora mismo!":"En este momento estamos cerrados."}`}],
 [/donde|ubicacion|direccion|centro comercial|mall|piso|nivel|estacionamiento/,()=>"Estamos dentro de Springfield Town Center, en el nivel superior, cerca de &pizza (el lado del antiguo JCPenney)."],
 [/envio|entrega|domicilio|enviar|delivery/,()=>"Ofrecemos entrega local GRATIS a menos de 10 millas de Springfield Town Center en pedidos de más de $50. Elige \"Free local delivery\" en tu bolsa."],
 [/recoger|reservar|apartar/,()=>"Agrega los productos a tu bolsa, elige recoger en tienda y envíanos tu pedido. Lo tendremos listo el mismo día."],
 [/devolucion|devolver|regresar|cambio|cambiar|reembolso/,()=>"Puedes cambiar tus productos en la tienda dentro de los 5 días posteriores a la compra."],
 [/regalo|caja|envolver|cumpleanos|aniversario/,()=>"¡Sí! Tenemos cajas de regalo y empacamos tu compra lista para regalar. Nuestros perfumes de Dubái son un regalo perfecto."],
 [/pago|pagar|tarjeta|efectivo/,()=>"Puedes pagar en línea o en la tienda al recoger tu pedido."],
 [/telefono|llamar|contacto|correo|numero/,()=>`Llámanos o envíanos un mensaje al ${PHONE}, o escríbenos a ${EMAIL}.`],
 [/iman|imanes|recuerdo|souvenir|virginia|washington/,()=>"Nuestros imanes de recuerdo de Virginia y Washington D.C. cuestan $6.99 cada uno. ¡Compra 5 y llévate 1 gratis! Toca \"Souvenirs & Gifts\" para verlos."],
 [/perfume|fragancia|colonia|oud/,()=>"Tenemos perfumes originales de Dubái de larga duración, de Lattafa, Al Haramain y más. Dime el nombre del perfume (por ejemplo \"Yara Pink\" o \"Khamrah\") y te doy el precio más reciente."],
 [/precio|cuanto|cuesta|oferta|descuento|rebaja/,()=>"¡Oferta navideña: 20% de descuento en perfumes originales de Dubái! Dime el nombre del producto y te doy su precio más reciente."]];
function productReplyES(p){
 if(p.dubai)return `${p.name}\n${money(p.price)}  (antes ${money(p.was)}) · Ahorra 20%, oferta navideña\n✓ Perfume original de Dubái 100% garantizado\n✓ Fragancia de larga duración\nCompra con confianza: recógelo hoy en Springfield Town Center o recibe entrega local gratis en pedidos de más de $50.\n¿Tienes alguna pregunta? Nuestro gerente de tienda te ayuda con gusto: ${PHONE}.`;
 return `${p.name}\n${money(p.price)}\nPide en línea y recógelo el mismo día en Springfield Town Center, o recibe entrega local gratis en pedidos de más de $50.\n¿Tienes alguna pregunta? Nuestro gerente de tienda te ayuda con gusto: ${PHONE}.`}
const NF=x=>x.normalize("NFD");
const mk=(arr)=>arr.map(([src,f])=>[new RegExp(NF(src)),f]);
const KB_BN=mk([
 ["^(হ্যালো|হাই|সালাম|আসসালামু|আস্সালামু|নমস্কার|salam|assalamu|hello|hi)",()=>"হ্যালো! Vartique World-এ আপনাকে স্বাগতম। খোলার সময়, ঠিকানা, ডেলিভারি, এক্সচেঞ্জ বা যেকোনো প্রোডাক্টের দাম জিজ্ঞেস করুন।"],
 ["ধন্যবাদ|থ্যাংক|dhonnobad|thanks",()=>"আপনাকেও ধন্যবাদ! শিগগিরই দোকানে দেখা হবে, আশা করি।"],
 ["সময়|খোলা|বন্ধ|কখন|রবিবার|আজ|khola|bondho|kokhon|shomoy|somoy|time",()=>{const st=status();return`আমরা সোমবার থেকে শনিবার সকাল ১০টা থেকে রাত ৯টা, আর রবিবার সকাল ১১টা থেকে সন্ধ্যা ৭টা পর্যন্ত খোলা থাকি। ${st.open?"এই মুহূর্তে আমরা খোলা আছি!":"এই মুহূর্তে আমরা বন্ধ।"}`}],
 ["কোথায়|ঠিকানা|লোকেশন|মল|তলা|পার্কিং|kothay|kotay|koi|thikana|location|mall",()=>"আমরা Springfield Town Center-এর উপরের তলায়, &pizza-র কাছে (আগের JCPenney-র দিকে)।"],
 ["ডেলিভারি|হোম|পাঠা|শিপিং|delivery|deliveri|pathan|pathaben",()=>"Springfield Town Center থেকে ১০ মাইলের মধ্যে $50-এর বেশি অর্ডারে আমরা ফ্রি লোকাল ডেলিভারি দিই।"],
 ["পিকআপ|রিজার্ভ|রেখে",()=>"প্রোডাক্ট ব্যাগে যোগ করুন, স্টোর পিকআপ বেছে নিন আর অর্ডার পাঠান। একই দিনে দোকানে রেডি থাকবে।"],
 ["এক্সচেঞ্জ|বদল|ফেরত|রিটার্ন|রিফান্ড|exchange|bodol|ferot|return",()=>"কেনার ৫ দিনের মধ্যে দোকানে এসে প্রোডাক্ট এক্সচেঞ্জ করতে পারবেন।"],
 ["গিফট|উপহার|বক্স|প্যাক|জন্মদিন|gift|box|pack",()=>"জি! আমাদের গিফট বক্স আছে, উপহার দেওয়ার মতো করে প্যাক করে দিই। আমাদের অরিজিনাল দুবাই পারফিউম উপহার হিসেবে দারুণ।"],
 ["পেমেন্ট|কার্ড|ক্যাশ|টাকা দি",()=>"অনলাইনে অথবা দোকানে পিকআপের সময় পেমেন্ট করতে পারবেন।"],
 ["ফোন|নম্বর|নাম্বার|যোগাযোগ|ইমেইল|কল|phone|number|nombor|email",()=>`কল বা টেক্সট করুন ${PHONE} নম্বরে, অথবা ইমেইল করুন ${EMAIL}-এ।`],
 ["ম্যাগনেট|সুভেনির|স্যুভেনির|সুভেনিয়ার|magnet|souvenir",()=>"আমাদের Virginia আর Washington D.C. স্যুভেনির ম্যাগনেট প্রতিটা $6.99। অফার: ৫টা কিনলে ১টা ফ্রি! দেখতে \"Souvenirs & Gifts\" ট্যাবে যান।"],
 ["পারফিউম|সুগন্ধি|আতর|পারফিউমস|perfume|parfum|ator",()=>"আমাদের কাছে Lattafa, Al Haramain-সহ দীর্ঘস্থায়ী অরিজিনাল দুবাই পারফিউম আছে। পারফিউমের নাম বলুন (যেমন \"Yara Pink\" বা \"Khamrah\"), আমি সর্বশেষ দাম জানিয়ে দেবো।"],
 ["দাম|কত|প্রাইস|ছাড়|অফার|ডিসকাউন্ট|dam|daam|koto|offer|discount|chhar",()=>"হলিডে সেল: অরিজিনাল দুবাই পারফিউমে এখন ২০% ছাড়! প্রোডাক্টের নাম বলুন, আমি তার সর্বশেষ দাম জানিয়ে দেবো।"]]);
const KB_AR=mk([
 ["^(مرحبا|اهلا|أهلا|السلام|هلا)",()=>"أهلًا وسهلًا بك في Vartique World! اسألني عن أوقات العمل أو الموقع أو التوصيل أو الاستبدال أو سعر أي منتج."],
 ["شكرا|شكرًا|مشكور",()=>"على الرحب والسعة! نتمنى رؤيتك قريبًا في المتجر."],
 ["ساعات|مفتوح|تفتح|تغلق|متى|الأحد|الاحد|اليوم|دوام",()=>{const st=status();return`نفتح من الاثنين إلى السبت من 10 صباحًا حتى 9 مساءً، ويوم الأحد من 11 صباحًا حتى 7 مساءً. ${st.open?"نحن مفتوحون الآن!":"نحن مغلقون الآن."}`}],
 ["أين|اين|عنوان|موقع|مكان|الطابق|مول",()=>"نحن داخل سبرينغفيلد تاون سنتر (Springfield Town Center)، في الطابق العلوي، بالقرب من &pizza (جهة متجر JCPenney سابقًا)."],
 ["توصيل|شحن|ترسل|المنزل",()=>"نوفّر توصيلًا محليًا مجانيًا ضمن 10 أميال من سبرينغفيلد تاون سنتر للطلبات التي تزيد عن 50 دولارًا."],
 ["استلام|حجز|احجز",()=>"أضف المنتجات إلى حقيبتك، واختر الاستلام من المتجر، وأرسل طلبك. سيكون جاهزًا في نفس اليوم."],
 ["استبدال|تبديل|ارجاع|إرجاع|استرجاع|استرداد",()=>"يمكنك استبدال المنتجات في المتجر خلال 5 أيام من الشراء."],
 ["هدية|هدايا|تغليف|علبة|عيد ميلاد",()=>"نعم! لدينا علب هدايا ونغلّف مشترياتك جاهزة للإهداء. عطور دبي الأصلية لدينا هدية مثالية."],
 ["دفع|بطاقة|نقد|كاش",()=>"يمكنك الدفع عبر الإنترنت أو في المتجر عند الاستلام."],
 ["هاتف|رقم|اتصال|تواصل|ايميل|بريد",()=>`اتصل بنا أو أرسل رسالة على ${PHONE}، أو راسلنا على ${EMAIL}.`],
 ["مغناطيس|مغناطيسات|تذكار|تذكارية",()=>"مغناطيسات تذكارية لفرجينيا وواشنطن العاصمة بسعر 6.99 دولار للقطعة. عرض: اشترِ 5 واحصل على 1 مجانًا! اضغط \"Souvenirs & Gifts\" لمشاهدتها."],
 ["عطر|عطور|بخور|دهن",()=>"لدينا عطور دبي أصلية تدوم طويلًا من لطافة والحرمين وغيرها. أخبرني باسم العطر (مثل \"Yara Pink\" أو \"Khamrah\") وسأعطيك أحدث سعر."],
 ["سعر|اسعار|أسعار|كم|بكم|خصم|عرض|تخفيض",()=>"عرض العطلات: خصم 20% على عطور دبي الأصلية! أخبرني باسم المنتج وسأعطيك سعره الحالي."]]);
const ALIAS=[["ইয়ারা","yara"],["ইয়ারা","yara"],["ইয়ারা","yara"],["পিংক","pink"],["পিঙ্ক","pink"],["গোলাপি","pink"],["খামরাহ","khamrah"],["খামরা","khamrah"],["খামরাহ্","khamrah"],["আসাদ","asad"],["এলিক্সির","elixir"],["এলিক্সার","elixir"],["হায়াতি","hayaati"],["হায়াতি","hayaati"],["বারাকাত","barakkat"],["বারাক্কাত","barakkat"],["কনফেশন","confession"],["হিজ","his"],["হার","her"],["অ্যারাবিয়ান","arabian"],["আরাবিয়ান","arabian"],["নাইট","night"],["উদ","oud"],["ঊদ","oud"],["দুখান","dukhan"],["মিরা","mira"],["ওয়াহা","waha"],["হারামাইন","haramain"],["অ্যাম্বার","amber"],["সাদা","white"],["হোয়াইট","white"],["সাকিনা","sakeena"],["আসওয়াদ","aswad"],["আওসাদ","awsad"],["হারিম","hareem"],["হারেম","hareem"],["সুলতান","sultan"],["হাওয়াস","hawas"],["হাওয়াস","hawas"],["বারবন","bourbon"],["বোরবন","bourbon"],["মালেকি","maleky"],["আফনান","afnan"],["ওডিসি","odyssey"],["ঈমান","emaan"],["ইমান","emaan"],["আলপাইন","alpine"],["সুলতান","sultan"],["এস্কেপ","escape"],["তিয়ামো","tiamo"],["জাহারাত","zaharat"],["মিস ভিক্টোরিয়া","miss victoria"],["রামজ","ramz"],["শামস","shams"],["ইন্টেন্স","intense"],["মাস্ক","musk"],["শাহীন","shaheen"],["শাহিন","shaheen"],["নাফিসা","nafisa"],["ডেলিস","delice"],["রুম্বা","rumba"],["পিংক পার্ল","pink pearl"],["বেস্ট গার্ল","best girl"],["রুজ","rouge"],["অ্যাবসোলু","absolu"],["ক্লাব দে নুই","club nuit"],["ক্লাব","club"],["মাইলস্টোন","milestone"],["ইয়াম ইয়াম","yum"],["ইয়াম","yum"],["চকলেট","chocolat"],["শকোলা","chocolat"],["মেগা","mega"],["ম্যান্ডারিন","mandarin"],["আন্দালুসি","andalusi"],["মারওয়া","marwa"],["অডিসি","odyssey"],["আরমাফ","armaf"],["পিওর","pure"],["এলিগেন্স","elegance"],["কান্নাস","qannas"],["আল কান্নাস","qannas"],["অ্যামেথিস্ট","amethyst"],["মিস্টিক","mystique"],["ডেলাইলা","delilah"],["দেলিলা","delilah"],["খলিফা","khalifah"],["খালিফা","khalifah"],["সাকীনা","sakeena"],["বাদি","badee"],["বাদে","badee"],["আভান্ট","avant"],["অ্যাভান্ট","avant"],["কিউবা","cuba"],["একলেয়ার","eclaire"],["এক্লেয়ার","eclaire"],["আনগাম","angham"],["আংহাম","angham"],["ফাখার","fakhar"],["ফখর","fakhar"],["রোজ","rose"],["গোল্ড","gold"],["সিলভার","silver"],["মোই","moi"],["ময়","moi"],["কালো","black"],["ব্ল্যাক","black"],["বাদামি","brown"],["ব্রাউন","brown"],["লাল","red"],["ক্যান্ডি","candy"],["তুস","tous"],["জানজিবার","zanzibar"],["ক্যাপিবারা","capybara"],["হ্যালো কিটি","hello kitty"],["মাইলস্টোন","milestone"],["মারওয়া","marwa"],
 ["يارا","yara"],["سكينة","sakeena"],["ايمان","emaan"],["إيمان","emaan"],["سلطان","sultan"],["زهرة العود","zaharat"],["رمز لطافة","ramz"],["رمز","ramz"],["شمس الإمارات","shams"],["مسك العود","musk oud"],["شاهين","shaheen"],["نفيسة","nafisa"],["مروة","marwa"],["الأندلسي","andalusi"],["الاندلسي","andalusi"],["أوساد","awsad"],["حريم السلطان","hareem sultan"],["هوس","hawas"],["بوربون","bourbon"],["الملكي","maleky"],["الجوهر الذهبي","gold elixir"],["افنان","afnan"],["القناص","qannas"],["قناص","qannas"],["جمشت","amethyst"],["دليلة","delilah"],["الخليفة","khalifah"],["بديع العود","badee"],["بديع","badee"],["كوبا","cuba"],["اكلير","eclaire"],["إكلير","eclaire"],["انغام","angham"],["أنغام","angham"],["فخر لطافة","fakhar"],["فخر","fakhar"],["ذهبي","gold"],["فضي","silver"],["خمرة","khamrah"],["خمره","khamrah"],["أسد","asad"],["اسد","asad"],["حياتي","hayaati"],["بركات","barakkat"],["عود","oud"],["دخان","dukhan"],["ميرا","mira"],["واحة","waha"],["الحرمين","haramain"],["عنبر","amber"],["وردي","pink"],["أبيض","white"],["ابيض","white"],["أسود","aswad black"],["اسود","aswad black"],["بني","brown"],["أحمر","red"],["احمر","red"],["كاندي","candy"],["إليكسير","elixir"],["اليكسير","elixir"],["اعتراف","confession"],["ليالي عربية","arabian night"],["زنجبار","zanzibar"],["توس","tous"]].map(([k,v])=>[NF(k),v]).sort((a,b)=>b[0].length-a[0].length);
const xlate=q=>{let t=NF(q);for(const [k,v] of ALIAS)t=t.split(k).join(" "+v+" ");return t};
const BNL=/\b(dam|daam|koto|kothay|kotay|ache|achhe|apnader|apnar|khola|bondho|dhonnobad|lagbe|dokan|deben|den|ase)\b/;
function lang(q){if(/[ঀ-৿]/.test(q))return"bn";if(/[؀-ۿ]/.test(q))return"ar";if(isES(q))return"es";const d=deacc(q);if(BNL.test(d))return"bn";return"en"}
const LKB={en:KB,es:KB_ES,bn:KB_BN,ar:KB_AR};
const GREET={en:/^(hi|hello|hey|salam|assalam|thanks|thank you)\b/,es:/^(hola|buenas|buenos|gracias)\b/,bn:new RegExp(NF("^(হ্যালো|হাই|সালাম|আসসালামু|আস্সালামু|নমস্কার|ধন্যবাদ)")),ar:/^(مرحبا|اهلا|أهلا|السلام|هلا|شكرا)/};
const FALLBACK={en:()=>`Good question! I don't have that answer yet. Please call or text ${PHONE} and our store manager will help you right away.`,es:()=>`¡Buena pregunta! Todavía no tengo esa respuesta. Llama o envía un mensaje al ${PHONE} y nuestro gerente de tienda te ayudará enseguida.`,bn:()=>`ভালো প্রশ্ন! এর উত্তর এখনো আমার কাছে নেই। ${PHONE} নম্বরে কল বা টেক্সট করুন, আমাদের স্টোর ম্যানেজার সাথে সাথে সাহায্য করবেন।`,ar:()=>`سؤال رائع! ليست لدي الإجابة بعد. اتصل أو أرسل رسالة على ${PHONE} وسيساعدك مدير المتجر فورًا.`};
function productReplyBN(p){const tail=`\nকোনো প্রশ্ন আছে? আমাদের স্টোর ম্যানেজার সাহায্য করতে প্রস্তুত: ${PHONE}।`;
 if(p.dubai)return `${p.name}\n${money(p.price)}  (আগে ${money(p.was)}) · ২০% ছাড়, হলিডে সেল\n✓ ১০০% অরিজিনাল দুবাই পারফিউম, গ্যারান্টিসহ\n✓ দীর্ঘস্থায়ী সুগন্ধ\nনিশ্চিন্তে কিনুন: আজই Springfield Town Center থেকে নিয়ে যান, অথবা $50-এর বেশি অর্ডারে ফ্রি লোকাল ডেলিভারি নিন।`+tail;
 return `${p.name}\n${money(p.price)}\nঅনলাইনে অর্ডার করে একই দিনে Springfield Town Center থেকে নিয়ে যান, অথবা $50-এর বেশি অর্ডারে ফ্রি লোকাল ডেলিভারি নিন।`+tail}
function productReplyAR(p){const tail=`\nلديك سؤال؟ يسعد مدير المتجر بمساعدتك: ${PHONE}.`;
 if(p.dubai)return `${p.name}\n${money(p.price)}  (كان ${money(p.was)}) · وفّر 20%، عرض العطلات\n✓ عطر دبي أصلي 100% مضمون\n✓ رائحة تدوم طويلًا\nاشترِ بثقة: استلمه اليوم من سبرينغفيلد تاون سنتر، أو احصل على توصيل محلي مجاني للطلبات فوق 50 دولارًا.`+tail;
 return `${p.name}\n${money(p.price)}\nاطلب عبر الإنترنت واستلمه في نفس اليوم من سبرينغفيلد تاون سنتر، أو احصل على توصيل محلي مجاني للطلبات فوق 50 دولارًا.`+tail}
const PR={en:productReply,es:productReplyES,bn:productReplyBN,ar:productReplyAR};
const UI={en:{add:"Add to bag",added:"Added to bag ✓",opt:n=>`We have ${n} options. Which one would you like the price for?`,pre:""},es:{add:"Añadir a la bolsa",added:"Añadido ✓",opt:n=>`Tenemos ${n} opciones. ¿De cuál quieres saber el precio?`,pre:"precio "},bn:{add:"ব্যাগে যোগ করুন",added:"যোগ হয়েছে ✓",opt:n=>`আমাদের ${n}টি অপশন আছে। কোনটার দাম জানতে চান?`,pre:"দাম "},ar:{add:"أضف إلى الحقيبة",added:"تمت الإضافة ✓",opt:n=>`لدينا ${n} خيارات. أيّها تريد معرفة سعره؟`,pre:"سعر "}};
export function answer(q,force){const L=force||lang(q),t=L==="en"?q.toLowerCase():L==="es"?deacc(q):NF(q.toLowerCase());
 if(GREET[L].test(t)&&t.trim().split(/\s+/).length<=3){for(const [re,f] of LKB[L]){if(re.test(t))return{L,s:f()}}}
 const found=findProducts(xlate(q));
 if(found.length===1)return{L,p:found[0]};
 if(found.length>1)return{L,list:found.slice(0,6)};
 for(const [re,f] of LKB[L]){if(re.test(t))return{L,s:f()}}
 return{L,s:FALLBACK[L]()}}

export { PR, UI };
export const offerLine=(p,L)=>(p.val?({en:"\n🎁 Mix & match any value perfumes: 1 for $9.99 · 2 for $18 · 3 for $24",es:"\n🎁 Combina perfumes económicos: 1 por $9.99 · 2 por $18 · 3 por $24",bn:"\n🎁 যেকোনো ভ্যালু পারফিউম মিলিয়ে: ১টা $9.99 · ২টা $18 · ৩টা $24",ar:"\n🎁 اخلط أي عطور اقتصادية: 1 بـ 9.99$ · 2 بـ 18$ · 3 بـ 24$"})[L]:"")+(p.mag?({en:"\n🎁 Buy 5, Get 1 Free on all magnets!",es:"\n🎁 ¡Compra 5 imanes y llévate 1 gratis!",bn:"\n🎁 ৫টা ম্যাগনেট কিনলে ১টা ফ্রি!",ar:"\n🎁 اشترِ 5 مغناطيسات واحصل على 1 مجانًا!"})[L]:"");
export const CHIPS=["Yara Pink price?","Are you open now?","Where are you in the mall?","Do you deliver?","Exchange policy?"];
export const WELCOME="Hi! I'm the Vartique World assistant. Ask about hours, location, delivery, exchanges, gifts or any product price.\nAsk in your language: English, Español, বাংলা, العربية.";
