import { createContext, useState, useEffect } from "react";
import axios from "axios";

export const ApiContext = createContext();

export const ApiProvider = ({ children }) => {
    const [loading, setLoading] = useState(false);
    const [error, setError] = useState(null);
    const [categories, setCategories] = useState([]);

    // Universal request handler
    const request = async (method, url, data = null) => {
        setLoading(true);
        setError(null);
        try {
            const res = await axios({
                method,
                url,
                data,
                headers: { "Content-Type": "application/json" },
            });
            return res.data;
        } catch (err) {
            setError(err.response?.data?.message || err.message);
            return null;
        } finally {
            setLoading(false);

        }
    };

    const getData = (url) => request("GET", url);
    const postData = (url, payload) => request("POST", url, payload);
    const putData = (url, payload) => request("PUT", url, payload);
    const patchData = (url, payload) => request("PATCH", url, payload);
    const deleteData = (url) => request("DELETE", url);

    useEffect(() => {
        const fetchCategories = async () => {
            const res = await getData("http://localhost:8080/api/category");
            if (res?.data) {
                setCategories(res.data);
            }
        };
        fetchCategories();
    }, []);

    return (
        <ApiContext.Provider
            value={{
                loading,
                error,
                categories,
                getData,
                postData,
                putData,
                patchData,
                deleteData,
            }}
        >
            {children}
        </ApiContext.Provider>
    );
};
