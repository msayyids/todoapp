import React, { useContext, useEffect, useState } from "react";
import { ApiContext } from "../context/context";
import {
    Card,
    Tag,
    Space,
    Button,
    Popconfirm,
    message,
    Spin,
    Pagination,
    Flex,
} from "antd";
import {
    DeleteOutlined,
    EditOutlined,
    CheckCircleOutlined,
    ClockCircleOutlined,
} from "@ant-design/icons";
import EditTodo from "./EditTodo.jsx";

function TodoList() {
    const { getData, deleteData, patchData,loading,categories } = useContext(ApiContext);

    const [todos, setTodos] = useState([]);
    const [pagination, setPagination] = useState({
        current: 1,
        pageSize: 10,
        total: 0,
    });
    const [editOpen, setEditOpen] = useState(false);
    const [selectedTodo, setSelectedTodo] = useState(null);

    const fetchTodos = async (page = 1, limit = 10) => {
        const res = await getData(`http://localhost:8080/api/todos?page=${page}&limit=${limit}`);

        if (res) {
            const items = res.data || [];
            const paging = res.pagination;

            setTodos(items);

            setPagination({
                current: paging.current_page,
                pageSize: paging.per_page,
                total: paging.total,
            });
        }
    };

    useEffect(() => {
        fetchTodos();
    }, []);




    const handlePageChange = (page, pageSize) => {
        fetchTodos(page, pageSize);
    };

    const handleDelete = async (id) => {
        const res = await deleteData(`http://localhost:8080/api/todos/${id}`);
        if (res) {
            message.success("Todo berhasil dihapus");
            fetchTodos(pagination.current, pagination.pageSize);
        }
    };

    const handleEditClick = (todo) => {
        setSelectedTodo(todo);
        setEditOpen(true);
    };

    const handleUpdateTodo = async (values) => {
        if (!selectedTodo) return;
        const res = await patchData(`http://localhost:8080/api/todos/${selectedTodo.Id}`, values);
        if (res) {
            message.success("Todo berhasil diperbarui");
            fetchTodos(pagination.current, pagination.pageSize);
            setEditOpen(false);
        }
    };


    const priorityColor = {
        high: "red",
        medium: "orange",
        low: "green",
    };

    return (
        <div style={{ padding: 20, maxWidth: 900, margin: "0 auto" }}>
            <h2 style={{ marginBottom: 20 }}>Todo List</h2>

            <Spin spinning={loading}>
                <Flex vertical gap={16}>
                    {todos.map((item) => (
                        <Card
                            key={item.Id}
                            variant="outlined"
                            style={{ borderRadius: 10 }}
                            title={
                                <Space>
                                    <b>{item.Title}</b>
                                    <Tag color={priorityColor[item.Priority]}>{item.Priority}</Tag>
                                    {item.Completed ? (
                                        <Tag color="green" icon={<CheckCircleOutlined />}>Done</Tag>
                                    ) : (
                                        <Tag icon={<ClockCircleOutlined />}>Pending</Tag>
                                    )}
                                </Space>
                            }
                            extra={
                                <Space>
                                    <Button
                                        size="small"
                                        icon={<EditOutlined />}
                                        onClick={() => handleEditClick(item)}
                                    />


                                    <Popconfirm
                                        title="Hapus todo ini?"
                                        onConfirm={() => handleDelete(item.Id)}
                                        okText="Ya"
                                        cancelText="Tidak"
                                    >
                                        <Button size="small" danger icon={<DeleteOutlined />} />
                                    </Popconfirm>
                                </Space>
                            }
                        >
                            <div
                                style={{
                                    display: "flex",
                                    justifyContent: "space-between",
                                    alignItems: "center",
                                    whiteSpace: "nowrap",
                                    overflow: "hidden",
                                    textOverflow: "ellipsis",
                                    gap: 40,
                                }}
                            >
                                <p style={{ margin: 0 }}>
                                    <b>Description:</b> {item.Description}
                                </p>

                                <p style={{ margin: 0 }}>
                                    <b>Due Date:</b> {new Date(item.DueDate).toLocaleString("id-ID")}
                                </p>

                                <p style={{ margin: 0 }}>
                                    <b>Category:</b> {categories.find(c => c.id === item.categoryId)?.Name || "Unknown"}
                                </p>
                            </div>
                        </Card>
                    ))}
                </Flex>

                <div
                    style={{
                        display: "flex",
                        justifyContent: "center",
                        marginTop: 20,
                    }}
                >
                    <Pagination
                        current={pagination.current}
                        pageSize={pagination.pageSize}
                        total={pagination.total}
                        onChange={handlePageChange}
                    />
                </div>



            </Spin>
            {selectedTodo && (
                <EditTodo
                    open={editOpen}
                    onClose={() => setEditOpen(false)}
                    todo={selectedTodo}
                    onSubmit={handleUpdateTodo}
                />
            )}
        </div>
    );
}

export default TodoList;
