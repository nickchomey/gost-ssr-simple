export default function Person(person = { name: "Peanuts", age: 10 }) {
    return Esc`
    <li>Name: ${person.name} | Age: ${person.age} </li>
`;
}