import React, {useState, useEffect} from 'react'

const API = 'http://localhost:8080'

function Login({onLogin}){
  const [username,setUsername]=useState('')
  const [password,setPassword]=useState('')
  const submit = async ()=>{
    const res = await fetch(API+'/users/login',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({username,password})})
    if(res.ok){
      const j = await res.json()
      localStorage.setItem('token', j.token)
      onLogin()
    } else {
      alert('Invalid username/password')
    }
  }
  return <div style={{padding:20}}>
    <h2>Login</h2>
    <input placeholder="username" value={username} onChange={e=>setUsername(e.target.value)} />
    <br />
    <input placeholder="password" type="password" value={password} onChange={e=>setPassword(e.target.value)} />
    <br />
    <button onClick={submit}>Login</button>
  </div>
}

function App(){
  const [logged,setLogged]=useState(!!localStorage.getItem('token'))
  const [items,setItems]=useState([])
  const [cartId,setCartId]=useState(null)

  useEffect(()=>{ if(logged) loadItems() },[logged])

  async function loadItems(){
    const res = await fetch(API+'/items')
    const j = await res.json()
    setItems(j)
  }

  async function addToCart(item){
    const token = localStorage.getItem('token')
    if(!token) return alert('login required')
    const res = await fetch(API+'/carts',{
      method:'POST',headers:{'Content-Type':'application/json','Authorization':'Bearer '+token},body:JSON.stringify({item_id:item.id})
    })
    if(res.ok){
      const j = await res.json()
      setCartId(j.cart_id || j.CartID || null)
      alert('Added to cart')
    } else {
      alert('failed to add')
    }
  }

  async function showCart(){
    const token = localStorage.getItem('token')
    const res = await fetch(API+'/carts',{headers:{'Authorization':'Bearer '+token}})
    const j = await res.json()
    alert(JSON.stringify(j))
  }

  async function showOrders(){
    const token = localStorage.getItem('token')
    const res = await fetch(API+'/orders',{headers:{'Authorization':'Bearer '+token}})
    const j = await res.json()
    alert(JSON.stringify(j.map(o=>({id:o.ID}))))
  }

  async function checkout(){
    const token = localStorage.getItem('token')
    // get cart for user (simple: list carts and pick first)
    const cr = await fetch(API+'/carts',{headers:{'Authorization':'Bearer '+token}})
    const carts = await cr.json()
    if(!carts || carts.length===0) return alert('Cart empty')
    const cart = carts[0]
    const res = await fetch(API+'/orders',{method:'POST',headers:{'Content-Type':'application/json','Authorization':'Bearer '+token},body:JSON.stringify({cart_id:cart.ID})})
    if(res.ok){
      alert('Order successful')
      loadItems()
    } else {
      alert('Order failed')
    }
  }

  if(!logged) return <Login onLogin={()=>setLogged(true)} />

  return <div style={{padding:20}}>
    <div style={{display:'flex',gap:10,marginBottom:10}}>
      <button onClick={checkout}>Checkout</button>
      <button onClick={showCart}>Cart</button>
      <button onClick={showOrders}>Order History</button>
      <button onClick={()=>{localStorage.removeItem('token'); setLogged(false)}}>Logout</button>
    </div>
    <h2>Items</h2>
    <ul>
      {items.map(it=> <li key={it.ID} style={{cursor:'pointer'}} onClick={()=>addToCart(it)}>{it.Name} - ${it.Price}</li>)}
    </ul>
  </div>
}

export default App
