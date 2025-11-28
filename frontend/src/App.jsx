import './App.css'
import CreateTodo from "./component/CreateTodo.jsx";
import Header from "./component/Header.jsx";
import TodoList from "./component/TodoList.jsx";

function App() {

  return (
    <>
        <Header />
        <CreateTodo/>
        <TodoList/>
    </>
  )
}

export default App
